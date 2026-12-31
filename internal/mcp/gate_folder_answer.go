package mcp

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/transfer"
)

// What the agent reads about a folder. Paths are the ones it sent, and names in the folder.
// A text that does not start with notTransferred tells the audit that something ran.
const (
	folderTooLargeFormat = notTransferred + ": the folder is too large, with %s%s in %s files%s. Expected at most " +
		"500 MB, 2,000 files and 100 MB for each file.%s Copy a smaller folder, or its parts one by one."
	folderClashFormat = notTransferred + ": %q is a file on one side and something else on the other. Expected a file for a " +
		"file and a folder for a folder: Pegasus removes nothing to make room."
	notDirectoryFormat   = notTransferred + ": %s %q is a file, and the other path is a folder: send the path of a folder."
	folderUnusableFormat = notTransferred + ": %s %q cannot be used: expected a folder that exists, or a new one in an existing folder."
	folderChangedFormat  = notTransferred + ": something in %s %q changed while Pegasus looked at it. Try again."

	folderNothingFormat = notTransferred + ": %s. Nothing in the folder was read, and nothing was written."
	folderPartialFormat = "The folder was copied in part: %s. %d of %d files are in place, each of them complete.%s The others " +
		"were not copied, and new folders may have been created. %s"
	folderEndedAt     = " It ended at %q, which was not written."
	folderUnsureAt    = " Whether %q is in place is unknown: look at it before you go on."
	folderDecidedText = "It was the decision of the user: do not repeat it. Ask them how to go on."
	folderAgainText   = "Once that is solved, the same call copies the rest."
	folderSkipsText   = " Files of up to 2 MB that the host has already are not copied again."

	moreLeftOutFormat = "left_out names the first %d of %d."
)

// maxLeftOutNamed bounds the answer of a call.
const maxLeftOutNamed = 100

var leftOutTexts = map[transfer.LeftOutReason]string{
	transfer.OffLimits:  "off limits to an agent",
	transfer.IsLink:     "symbolic link",
	transfer.IsSpecial:  "neither a file nor a folder",
	transfer.HasLinks:   "file with more than one name (hard links)",
	transfer.Unreadable: "not readable",
	transfer.OddName:    "name that cannot be used",
}

// folderPrepareFailure explains what a file has no word for, and leaves the rest to
// prepareFailure.
func folderPrepareFailure(ctx context.Context, request transfer.Request, err error) error {
	var (
		tooLarge *transfer.FolderTooLargeError
		clash    *transfer.FolderClashError
		failed   *transfer.PathError
	)
	switch {
	case ctx.Err() != nil || !errors.As(err, &failed) || isKnownPathFailure(err):
		return prepareFailure(ctx, request, err)
	case errors.As(err, &tooLarge):
		return &AgentError{Message: tooLargeText(tooLarge.Size)}
	case errors.As(err, &clash):
		return &AgentError{Message: fmt.Sprintf(folderClashFormat, clash.Name)}
	case failed.Local:
		return folderPathFailure("local_path", request.LocalPath, err)
	default:
		return folderPathFailure("remote_path", request.RemotePath, err)
	}
}

func folderPathFailure(field, path string, err error) error {
	format := folderUnusableFormat
	switch {
	case errors.Is(err, transfer.ErrNotDirectory):
		format = notDirectoryFormat
	case errors.Is(err, transfer.ErrChanged):
		format = folderChangedFormat
	}
	return &AgentError{Message: fmt.Sprintf(format, field, path)}
}

// isKnownPathFailure is for those that read the same for a file.
func isKnownPathFailure(err error) bool {
	return errors.Is(err, transfer.ErrInvalidPath) || errors.Is(err, transfer.ErrProtected) || errors.Is(err, transfer.ErrSymlink)
}

func tooLargeText(size transfer.FolderSize) string {
	atLeast, folders, alone := "", "", ""
	if size.IsCut {
		atLeast = "more than "
	}
	if size.Folders > transfer.MaxFolderFiles {
		folders = " and " + grouped(size.Folders) + " folders, of which 2,000 are allowed"
	}
	if size.TooLarge != "" {
		alone = fmt.Sprintf(" %q alone is over 100 MB.", size.TooLarge)
	}
	megabytes := grouped(int((size.Bytes+1<<20-1)>>20)) + " MB"
	return fmt.Sprintf(folderTooLargeFormat, atLeast, megabytes, grouped(size.Files), folders, alone)
}

// grouped writes a number as 9,340.
func grouped(number int) string {
	digits := strconv.Itoa(number)
	for at := len(digits) - 3; at > 0; at -= 3 {
		digits = digits[:at] + "," + digits[at:]
	}
	return digits
}

func (f *folderAttempt) output(tally *folderTally) TransferOutput {
	output := TransferOutput{Status: StatusCompleted, Bytes: tally.bytes, Files: tally.files, Unchanged: len(f.unchanged)}
	for _, left := range f.plan.LeftOut[:min(len(f.plan.LeftOut), maxLeftOutNamed)] {
		output.LeftOut = append(output.LeftOut, LeftOutFile{Name: left.Name, Reason: leftOutTexts[left.Reason]})
	}
	if count := len(f.plan.LeftOut); count > maxLeftOutNamed {
		output.Notice = fmt.Sprintf(moreLeftOutFormat, maxLeftOutNamed, count)
	}
	return output
}

// failure tells which files are in place, by where the copy ended.
func (f *folderAttempt) failure(ctx context.Context, tally *folderTally, err error) error {
	reason := failureReason(ctx, err)
	if !tally.hasFolders && !tally.hasRead {
		return &AgentError{Message: fmt.Sprintf(folderNothingFormat, reason)}
	}
	at := ""
	switch {
	case errors.Is(err, transfer.ErrCommit):
		at = fmt.Sprintf(folderUnsureAt, tally.current)
	case tally.current != "":
		at = fmt.Sprintf(folderEndedAt, tally.current)
	}
	return &AgentError{Message: fmt.Sprintf(folderPartialFormat, reason, tally.files, len(f.plan.Files), at, f.advice(ctx))}
}

func (f *folderAttempt) advice(ctx context.Context) string {
	cause := context.Cause(ctx)
	switch {
	case errors.Is(cause, errFolderStopped), errors.Is(cause, errTransferTaken):
		return folderDecidedText
	case f.plan.Direction.ToServer():
		return folderAgainText + folderSkipsText
	default:
		return folderAgainText
	}
}

// auditText is what the entry says once both folders were looked at. The names of the files
// come last: they are chosen by whoever made the folder.
func (f *folderAttempt) auditText() string {
	summary := f.summary("")
	names := make([]string, 0, len(f.plan.Files))
	for _, file := range f.plan.Files {
		names = append(names, file.Name)
	}
	return fmt.Sprintf("%s_file\nfolder: %d files, %d bytes\noverwrites: %d\nunchanged: %d\nleft out: %d\nfrom: %s\nto: %s\n"+
		"local_path sent: %s\nremote_path sent: %s\nfiles:\n%s",
		summary.Direction, summary.Files, summary.Bytes, summary.Overwritten, len(f.unchanged), len(f.plan.LeftOut),
		boundedField(summary.From), boundedField(summary.To), boundedField(f.plan.LocalPath), boundedField(f.plan.RemotePath),
		boundedField(strings.Join(names, "\n")))
}

// auditTextOf adds how far a copy got that did not complete.
func (f *folderAttempt) auditTextOf(tally *folderTally) string {
	ending := fmt.Sprintf("\ncopied: %d of %d files\nended at: %s\nfiles:", tally.files, len(f.plan.Files), boundedField(tally.current))
	return strings.Replace(f.auditText(), "\nfiles:", ending, 1)
}
