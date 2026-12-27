package mcp

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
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

// describeTransfer replaces the text of the entry, if the call has one.
func describeTransfer(ctx context.Context, text string) error {
	describe, isAudited := ctx.Value(describerKey{}).(describer)
	if !isAudited {
		return nil
	}
	if err := describe(ctx, text); err != nil {
		slog.Error("audit_write_failed", "stage", "transfer", "error", err.Error())
		return err
	}
	return nil
}

// transferText is what an entry says once both ends are open: where the paths
// really lead and what they were sent as.
func transferText(plan *transfer.Plan) string {
	summary := transferSummary(plan, "")
	return fmt.Sprintf("%s_file\nsize: %d bytes\noverwrites: %t\nfrom: %s\nto: %s\nlocal_path sent: %s\nremote_path sent: %s",
		summary.Direction, summary.Size, summary.Overwrites, boundedField(summary.From), boundedField(summary.To),
		boundedField(plan.LocalPath), boundedField(plan.RemotePath))
}

// noteTransferred adds how far a transfer got that did not complete. The agent
// is told even when that cannot be written, as with every result.
func noteTransferred(ctx context.Context, plan *transfer.Plan, read int64) {
	_ = describeTransfer(ctx, fmt.Sprintf("%s\nleft the source: %d of %d bytes", transferText(plan), read, plan.Source.Size()))
}

// askedTransfer is the entry of a transfer before anything looked at it. The
// paths are quoted: the agent chose them and could fake lines.
func askedTransfer(tool ToolName, request transfer.Request) string {
	return fmt.Sprintf("%s\nlocal_path: %s\nremote_path: %s", tool,
		boundedField(strconv.Quote(request.LocalPath)), boundedField(strconv.Quote(request.RemotePath)))
}

// maxFieldBytes leaves room for four paths in one entry (issue #24).
const maxFieldBytes = 1900

// boundedField cuts the middle out of a long path, so that one cannot push the
// next out of the entry. The end stays, as it holds the name of the file.
func boundedField(text string) string {
	if len(text) <= maxFieldBytes {
		return text
	}
	const half = maxFieldBytes / 2
	return fmt.Sprintf("%s[... %d bytes cut ...]%s", text[:half], len(text)-2*half, text[len(text)-half:])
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
