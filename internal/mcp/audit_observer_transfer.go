package mcp

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/audit"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/transfer"
)

// describerKey carries the way to the entry of a transfer to the gate that
// learns what it really is.
type describerKey struct{}

type describer func(ctx context.Context, text string) error

// recordTransfer writes one entry per transfer, also for those that are denied
// or refused, before anything happens (issue #24).
func (g *auditGate) recordTransfer(ctx context.Context, call ToolCall, next ToolHandler) (ToolOutput, error) {
	attempt := g.attemptOf(call)
	writing, stop := context.WithTimeout(context.WithoutCancel(ctx), auditWriteLimit)
	id, err := g.journal.Begin(writing, attempt)
	stop()
	if err != nil {
		slog.Error("audit_write_failed", "client_id", call.Client, "stage", "before_transfer", "error", err.Error())
		return nil, &AgentError{Message: unrecordedTransferText}
	}
	describe := describer(func(ctx context.Context, text string) error {
		writing, stop := context.WithTimeout(context.WithoutCancel(ctx), auditWriteLimit)
		defer stop()
		return g.journal.Describe(writing, id, text)
	})
	output, err := next(context.WithValue(ctx, describerKey{}, describe), call)
	g.finish(call.Client, id, transferResult(call, output, err))
	return output, err
}

// describeTransfer adds where the paths really lead and the size to the entry.
func describeTransfer(ctx context.Context, plan *transfer.Plan, hostName string) error {
	describe, isAudited := ctx.Value(describerKey{}).(describer)
	if !isAudited {
		return nil
	}
	summary := transferSummary(plan, hostName)
	text := fmt.Sprintf("%s_file\nfrom: %s\nto: %s\nsize: %d bytes\noverwrites: %t\nlocal_path sent: %s",
		summary.Direction, summary.From, summary.To, summary.Size, summary.Overwrites, plan.LocalPath)
	if err := describe(ctx, text); err != nil {
		slog.Error("audit_write_failed", "stage", "before_transfer", "error", err.Error())
		return err
	}
	return nil
}

// askedTransfer is the entry of a transfer before anything looked at it. The
// paths are quoted: the agent chose them and could fake lines.
func askedTransfer(tool ToolName, request transfer.Request) string {
	return fmt.Sprintf("%s\nlocal_path: %q\nremote_path: %q", tool, request.LocalPath, request.RemotePath)
}

func transferResult(call ToolCall, output ToolOutput, err error) audit.Result {
	decision := call.Decision()
	result := audit.Result{Decision: audit.Decision(decision), Outcome: audit.OutcomeNotRun}
	if err != nil {
		if decision == ApprovedByUser && !saysNotTransferred(err) {
			result.Outcome = audit.OutcomeUnknown
		}
		return result
	}
	if answer, isTransfer := output.(TransferOutput); isTransfer && answer.Status == StatusCompleted {
		result.Outcome = audit.OutcomeCompleted
	}
	return result
}

func saysNotTransferred(err error) bool {
	visible := readableError(err)
	return visible != nil && (visible.Message == unknownSessionText || strings.HasPrefix(visible.Message, notTransferred))
}
