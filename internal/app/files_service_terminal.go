package app

import (
	"errors"
	"strings"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// GoToFolder changes the folder of the shell on screen, as if the user had typed that.
// It types nothing unless the shell waits at an empty prompt of the user: then it fails
// with "files.not_at_prompt" and the command in the params, for the user to paste. A
// path with characters that do not show has no command.
//
//	err := service.GoToFolder(id, "/var/log")
func (f *FilesService) GoToFolder(id session.ID, folder string) error {
	if !strings.HasPrefix(folder, "/") || localName(folder) != folder {
		return &CodedError{Code: codeFilesNoCommand, Detail: "path with characters that do not show"}
	}
	command := "cd " + quoteForShell(folder)
	err := f.prompt.EnterAtPrompt(id, command)
	if errors.Is(err, session.ErrNotAtPrompt) {
		return &CodedError{
			Code: codeFilesNotAtPrompt, Detail: err.Error(), Params: map[string]string{"command": command},
		}
	}
	if err != nil {
		return codeError(err, filesFailureCode)
	}
	return nil
}

// quoteForShell is safe in bash and zsh: between single quotes nothing has a meaning but
// the quote itself, not even the ! of the history.
func quoteForShell(text string) string {
	return "'" + strings.ReplaceAll(text, "'", `'\''`) + "'"
}
