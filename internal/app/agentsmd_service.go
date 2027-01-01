package app

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/agentsmd"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
)

// Failure codes of this service, translated under errors in locales/en/agentsmd.json.
const (
	codeAgentsMDStorage ErrorCode = "agentsmd.storage"
	codeAgentsMDTooLong ErrorCode = "agentsmd.too_long"
	codeAgentsMDNotText ErrorCode = "agentsmd.not_text"
	codeAgentsMDChanged ErrorCode = "agentsmd.changed"
	codeAgentsMDNoHost  ErrorCode = "agentsmd.no_host"
	codeAgentsMDFolder  ErrorCode = "agentsmd.folder"
)

// agentsMDFiles is the part of agentsmd.Store this service uses.
type agentsMDFiles interface {
	Read(ctx context.Context, id host.ID) (agentsmd.File, error)
	Save(ctx context.Context, id host.ID, text string, seen agentsmd.Version) (agentsmd.File, error)
	Path(ctx context.Context, id host.ID) (string, error)
}

// fileManager shows files of this computer in the program of the desktop for them.
type fileManager interface {
	show(path string, isFile bool) error
}

// wailsFileManager implements fileManager.
type wailsFileManager struct{ wails *application.App }

func (w wailsFileManager) show(path string, isFile bool) error {
	return w.wails.Env.OpenFileManager(path, isFile)
}

// AgentsMDService is the frontend's access to the AGENTS.md of each host: the rules of
// the user that every agent reads before it works there.
//
//	service := NewAgentsMDService(store, desktop)
type AgentsMDService struct {
	files   agentsMDFiles
	desktop fileManager
}

// NewAgentsMDService returns the service over files.
//
//	application.NewService(NewAgentsMDService(deps.agentsMD, wailsFileManager{wails}))
func NewAgentsMDService(files agentsMDFiles, desktop fileManager) *AgentsMDService {
	return &AgentsMDService{files: files, desktop: desktop}
}

// composeAgentsMD keeps the files beside the database, where no tool of the agent reads
// or writes (ownDirectories). It needs the hosts.
func composeAgentsMD(deps *dependencies, desktop fileManager) {
	deps.agentsMD = agentsmd.NewStore(filepath.Join(filepath.Dir(sqlitedb.DefaultPath()), "servers"), deps.hosts)
	deps.agentsMDService = NewAgentsMDService(deps.agentsMD, desktop)
}

// ReadAgentsMD returns the file of a host, without text when it has none.
//
//	file, err := service.ReadAgentsMD(ctx, id)
func (a *AgentsMDService) ReadAgentsMD(ctx context.Context, id host.ID) (agentsmd.File, error) {
	file, err := a.files.Read(ctx, id)
	return file, codeAgentsMD(err)
}

// SaveAgentsMD replaces the file of a host and returns it as stored. It fails with
// "agentsmd.changed" when the file is not the one of version seen any more. Agents read
// it before their next call on the host.
//
//	saved, err := service.SaveAgentsMD(ctx, id, text, file.Version)
func (a *AgentsMDService) SaveAgentsMD(
	ctx context.Context, id host.ID, text string, seen agentsmd.Version,
) (agentsmd.File, error) {
	saved, err := a.files.Save(ctx, id, text, seen)
	if err != nil {
		return agentsmd.File{}, codeAgentsMD(err)
	}
	slog.Info("agents_md_saved", "host_id", id, "bytes", len(saved.Text))
	return saved, nil
}

// ShowAgentsMD shows the file of a host in the file manager, for the user to repair it
// with a program of their own.
//
//	err := service.ShowAgentsMD(ctx, id)
func (a *AgentsMDService) ShowAgentsMD(ctx context.Context, id host.ID) error {
	path, err := a.files.Path(ctx, id)
	if err != nil {
		return codeAgentsMD(err)
	}
	isFile := true
	if _, err := os.Lstat(path); errors.Is(err, fs.ErrNotExist) {
		path, isFile = filepath.Dir(path), false
	}
	if err := a.desktop.show(path, isFile); err != nil {
		return &CodedError{Code: codeAgentsMDFolder, Detail: err.Error()}
	}
	return nil
}

// codeAgentsMD returns a nil error for nil, which a nil *CodedError would not be.
func codeAgentsMD(err error) error {
	if err == nil {
		return nil
	}
	return codeError(err, agentsMDFailureCode)
}

func agentsMDFailureCode(err error) ErrorCode {
	switch {
	case errors.Is(err, agentsmd.ErrTooLong):
		return codeAgentsMDTooLong
	case errors.Is(err, agentsmd.ErrNotText):
		return codeAgentsMDNotText
	case errors.Is(err, agentsmd.ErrChanged):
		return codeAgentsMDChanged
	case errors.Is(err, host.ErrNotFound):
		return codeAgentsMDNoHost
	default:
		return codeAgentsMDStorage
	}
}
