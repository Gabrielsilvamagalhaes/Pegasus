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
	entry := &transferEntry{gate: g, id: id, client: call.Client}
	output, err := next(context.WithValue(ctx, transferEntryKey{}, entry), call)
	entry.close(transferResult(call, output, err))
	return output, err
}

// transferText is what an entry says once both ends are open: where the paths
// really lead and what they were sent as.
func transferText(plan *transfer.Plan) string {
	if plan.Direction == transfer.Edit {
		return editText(plan)
	}
	summary := transferSummary(plan, "")
	return fmt.Sprintf("%s_file\nsize: %d bytes\noverwrites: %t\nfrom: %s\nto: %s\nlocal_path sent: %s\nremote_path sent: %s",
		summary.Direction, summary.Size, summary.Overwrites, boundedField(summary.From), boundedField(summary.To),
		boundedField(plan.LocalPath), boundedField(plan.RemotePath))
}

// editText has nothing of what the edit writes: the content of files is in no log (issue
// #91).
func editText(plan *transfer.Plan) string {
	return fmt.Sprintf("edit_file\nsize: %d bytes\ncreates: %t\nfile: %s\nremote_path sent: %s",
		plan.Source.Size(), !plan.Destination.Exists(), boundedField(plan.Destination.Path()), boundedField(plan.RemotePath))
}

// refusedArguments leaves out those of an edit, which hold the content of a file.
func refusedArguments(tool ToolName, input RefusedInput) string {
	if tool == EditFileName {
		return fmt.Sprintf("%s\narguments left out: %d bytes", tool, len(input.Arguments))
	}
	return string(input.Arguments)
}

// noteTransferred adds how far a transfer got that did not complete. The agent
// is told even when that cannot be written, as with every result.
func noteTransferred(ctx context.Context, plan *transfer.Plan, read int64) {
	_ = transferEntryOf(ctx).describe(fmt.Sprintf("%s\nleft the source: %d of %d bytes", transferText(plan), read, plan.Source.Size()))
}

// askedTransfer is the entry of a transfer before anything looked at it. The
// paths are quoted: the agent chose them and could fake lines.
func askedTransfer(tool ToolName, request transfer.Request) string {
	if request.Direction == transfer.Edit {
		return fmt.Sprintf("%s\nremote_path: %s", tool, boundedField(strconv.Quote(request.RemotePath)))
	}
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
		if (decision == ApprovedByUser || decision == AllowedByPolicy) && !saysNotTransferred(err) {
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
