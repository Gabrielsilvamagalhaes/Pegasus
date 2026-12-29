package app

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/user"
	"path/filepath"
	"slices"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sshconfig"
)

// Failures of an import, translated under errors in
// locales/en/hostimport.json. Invalid values bring their codes from package host.
const (
	codeImportNoConfig   ErrorCode = "hostimport.no_config"
	codeImportUnreadable ErrorCode = "hostimport.unreadable"
)

// ImportableHost is a host of the SSH config, and what stands in its way.
//
//	importable := ImportableHost{Import: found, SavedAs: "web-1"}
type ImportableHost struct {
	host.Import
	// SavedAs is the name of a saved host with the same login, or empty.
	SavedAs string `json:"savedAs"`
	// Proxy is what the host is reached through, which Pegasus does not do, or empty.
	Proxy string `json:"proxy"`
	// Problem says why the host cannot be saved. It is nil for one that can.
	Problem *CodedError `json:"problem"`
}

// ImportableHosts is what the SSH config has to offer.
//
//	importable := ImportableHosts{Path: "/home/ana/.ssh/config", Hosts: hosts}
type ImportableHosts struct {
	Path  string           `json:"path"`
	Hosts []ImportableHost `json:"hosts"`
}

// configuredHosts is the part of sshconfig.Config this service uses.
type configuredHosts interface {
	Path() string
	Entries(ctx context.Context) ([]sshconfig.Entry, error)
}

// importedHosts is the part of host.Repository this service uses.
type importedHosts interface {
	List(ctx context.Context) ([]host.Host, error)
	Import(ctx context.Context, found []host.Import) ([]host.Host, error)
}

// HostImportService turns entries of ~/.ssh/config into saved hosts (issue #30).
// It reads the file only when asked, and never writes to it.
//
//	service := NewHostImportService(config, repository)
type HostImportService struct {
	config configuredHosts
	hosts  importedHosts
}

// NewHostImportService returns the service that copies from config to hosts.
//
//	application.NewService(NewHostImportService(userSSHConfig(), deps.hosts))
func NewHostImportService(config configuredHosts, hosts importedHosts) *HostImportService {
	return &HostImportService{config: config, hosts: hosts}
}

// ListImportableHosts reads the SSH config. Nothing is saved.
//
//	importable, err := service.ListImportableHosts(ctx)
func (h *HostImportService) ListImportableHosts(ctx context.Context) (ImportableHosts, error) {
	entries, err := h.config.Entries(ctx)
	if err != nil {
		return ImportableHosts{}, codeError(err, importReadFailureCode)
	}
	saved, err := h.hosts.List(ctx)
	if err != nil {
		return ImportableHosts{}, codeError(err, hostFailureCode)
	}
	listed := make([]ImportableHost, 0, len(entries))
	for _, entry := range entries {
		listed = append(listed, importableHost(entry, saved))
	}
	return ImportableHosts{Path: h.config.Path(), Hosts: listed}, nil
}

// ImportHosts saves the hosts the user picked, all of them or none.
//
//	saved, err := service.ImportHosts(ctx, picked)
func (h *HostImportService) ImportHosts(ctx context.Context, picked []host.Import) ([]host.Host, error) {
	saved, err := h.hosts.Import(ctx, picked)
	if err != nil {
		return nil, codeError(err, hostFailureCode)
	}
	slog.Info("hosts_imported", "count", len(saved))
	return saved, nil
}

func importableHost(entry sshconfig.Entry, saved []host.Host) ImportableHost {
	importable := ImportableHost{Import: importOf(entry), Proxy: entry.Proxy}
	if err := importable.Validate(); err != nil {
		importable.Problem = codeError(err, hostFailureCode)
	}
	isSame := func(other host.Host) bool { return other.SameLogin(importable.Details) }
	if i := slices.IndexFunc(saved, isSame); i >= 0 {
		importable.SavedAs = saved[i].Name
	}
	return importable
}

// importOf uses the password for an entry without a key file. ssh would try the
// keys with default names, but which of them the server takes is not known here.
func importOf(entry sshconfig.Entry) host.Import {
	authentication := host.Authentication{Method: host.PasswordAuth}
	if entry.IdentityFile != "" {
		authentication = host.Authentication{Method: host.KeyAuth, KeyPath: entry.IdentityFile}
	}
	return host.Import{
		Details: host.Details{
			Name: entry.Alias, Address: entry.Address, Port: entry.Port, User: entry.User, Tags: []host.Tag{},
		},
		Authentication: authentication,
	}
}

func importReadFailureCode(err error) ErrorCode {
	if errors.Is(err, sshconfig.ErrNoConfig) {
		return codeImportNoConfig
	}
	return codeImportUnreadable
}

// userSSHConfig is the configuration of whoever runs the application.
func userSSHConfig() *sshconfig.Config {
	folder := openSSHFolder()
	account := sshconfig.Account{Home: filepath.Dir(folder), LookupEnv: os.LookupEnv}
	if current, err := user.Current(); err == nil {
		account.User = current.Username
	} else {
		slog.Warn("login_name_unknown", "error", err.Error())
	}
	return sshconfig.New(filepath.Join(folder, "config"), sshconfig.DiskFiles{}, account)
}
