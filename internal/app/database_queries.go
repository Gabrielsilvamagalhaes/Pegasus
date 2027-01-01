package app

import (
	"context"
	"io"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/database"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mysql"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

// databaseDialogs asks the user for files of this computer. No choice is an empty one.
type databaseDialogs interface {
	chooseTarget(name string) (string, error)
	chooseCertificate() (string, error)
}

// wailsDatabaseDialogs are the dialogs of the operating system, over the window in use.
type wailsDatabaseDialogs struct{ wailsFileDialogs }

func (w wailsDatabaseDialogs) chooseCertificate() (string, error) {
	dialog := w.wails.Dialog.OpenFile().CanChooseFiles(true).SetTitle("Choose the certificate file")
	if window := w.wails.Window.Current(); window != nil {
		dialog.AttachToWindow(window)
	}
	return dialog.PromptForSingleSelection()
}

// composeDatabases builds the service over the tunnels to saved hosts.
func composeDatabases(
	storage database.Storage, tunnels *session.HostTunnels, keyring vault.SecretStore,
	dialogs databaseDialogs, history queryHistory, emit func(string, ...any) bool,
) *DatabaseService {
	connections := database.NewRepository(storage)
	routes := databaseRoutes{tunnels: tunnels, network: &net.Dialer{Timeout: ssh.ConnectTimeout}}
	passwords := database.NewPasswords(connections, keyring)
	return NewDatabaseService(connections, passwords, routes, dialogs, emit).withHistory(history)
}

// withDatabase calls work with the client of an open connection, for at most limit. A limit of
// zero is none.
func withDatabase[T any](
	ctx context.Context, service *DatabaseService, id database.ID, limit time.Duration,
	work func(ctx context.Context, client databaseClient) (T, error),
) (T, error) {
	client, err := service.open.client(id)
	if err != nil {
		var none T
		return none, err
	}
	if limit > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, limit)
		defer cancel()
	}
	return databaseCoded(work(ctx, client))
}

// DatabaseNames lists the databases that the user of a connection sees.
//
//	names, err := service.DatabaseNames(ctx, id)
func (d *DatabaseService) DatabaseNames(ctx context.Context, id database.ID) ([]string, error) {
	return withDatabase(ctx, d, id, databaseReadLimit, func(ctx context.Context, client databaseClient) ([]string, error) {
		return client.Databases(ctx)
	})
}

// DatabaseTables lists the tables and views of a database.
//
//	tables, err := service.DatabaseTables(ctx, id, "shop")
func (d *DatabaseService) DatabaseTables(
	ctx context.Context, id database.ID, name string,
) ([]mysql.TableSummary, error) {
	return withDatabase(ctx, d, id, databaseReadLimit,
		func(ctx context.Context, client databaseClient) ([]mysql.TableSummary, error) {
			return client.Tables(ctx, name)
		})
}

// DatabaseTable reads what a table is made of.
//
//	table, err := service.DatabaseTable(ctx, id, orders)
func (d *DatabaseService) DatabaseTable(
	ctx context.Context, id database.ID, ref mysql.TableRef,
) (mysql.Table, error) {
	return withDatabase(ctx, d, id, databaseReadLimit,
		func(ctx context.Context, client databaseClient) (mysql.Table, error) { return client.Table(ctx, ref) })
}

// TableCreateStatement returns the SQL that makes a table.
//
//	script, err := service.TableCreateStatement(ctx, id, orders)
func (d *DatabaseService) TableCreateStatement(
	ctx context.Context, id database.ID, ref mysql.TableRef,
) (string, error) {
	return withDatabase(ctx, d, id, databaseReadLimit,
		func(ctx context.Context, client databaseClient) (string, error) {
			return client.CreateStatement(ctx, ref)
		})
}

// TableRows reads one page of a table, after offset rows.
//
//	page, err := service.TableRows(ctx, id, orders, selection, 100)
func (d *DatabaseService) TableRows(
	ctx context.Context, id database.ID, ref mysql.TableRef, selection mysql.Selection, offset int,
) (mysql.Page, error) {
	return withDatabase(ctx, d, id, databaseReadLimit, func(ctx context.Context, client databaseClient) (mysql.Page, error) {
		return client.Rows(ctx, ref, selection, offset)
	})
}

// CountTableRows counts the rows of a selection, or returns -1 when that takes too long.
//
//	total, err := service.CountTableRows(ctx, id, orders, selection)
func (d *DatabaseService) CountTableRows(
	ctx context.Context, id database.ID, ref mysql.TableRef, selection mysql.Selection,
) (int64, error) {
	return withDatabase(ctx, d, id, databaseReadLimit, func(ctx context.Context, client databaseClient) (int64, error) {
		return client.Count(ctx, ref, selection)
	})
}

// PreviewTableChanges returns the SQL that ApplyTableChanges would run.
//
//	statements, err := service.PreviewTableChanges(ctx, id, orders, changes)
func (d *DatabaseService) PreviewTableChanges(
	ctx context.Context, id database.ID, ref mysql.TableRef, changes []mysql.Change,
) ([]string, error) {
	return withDatabase(ctx, d, id, databaseReadLimit, func(ctx context.Context, client databaseClient) ([]string, error) {
		return client.Preview(ctx, ref, changes)
	})
}

// ApplyTableChanges runs the changes in one transaction.
//
//	err := service.ApplyTableChanges(ctx, id, orders, changes)
func (d *DatabaseService) ApplyTableChanges(
	ctx context.Context, id database.ID, ref mysql.TableRef, changes []mysql.Change,
) error {
	_, err := withDatabase(ctx, d, id, databaseApplyLimit, func(ctx context.Context, client databaseClient) (bool, error) {
		return true, client.Apply(ctx, ref, changes)
	})
	slog.Info("database_changes_applied", "connection_id", id, "changes", len(changes), "ok", err == nil)
	return err
}

// RunDatabaseQuery runs what the user wrote in a tab, and keeps it in the history. It takes as long as it takes, until
// StopDatabaseQuery.
//
//	result, err := service.RunDatabaseQuery(ctx, id, "query-1", query)
func (d *DatabaseService) RunDatabaseQuery(
	ctx context.Context, id database.ID, tab mysql.TabID, query mysql.Query,
) (mysql.Result, error) {
	result, err := withDatabase(ctx, d, id, 0, func(ctx context.Context, client databaseClient) (mysql.Result, error) {
		return client.Run(ctx, tab, query)
	})
	d.rememberQuery(ctx, id, query, result, err)
	return result, err
}

// StopDatabaseQuery ends what a tab runs.
//
//	err := service.StopDatabaseQuery(ctx, id, "query-1")
func (d *DatabaseService) StopDatabaseQuery(ctx context.Context, id database.ID, tab mysql.TabID) error {
	client, err := d.open.client(id)
	if err == nil {
		client.Stop(ctx, tab)
	}
	return err
}

// CloseDatabaseQuery ends the connection of a tab that the user closed.
//
//	service.CloseDatabaseQuery(id, "query-1")
func (d *DatabaseService) CloseDatabaseQuery(id database.ID, tab mysql.TabID) {
	if client, err := d.open.client(id); err == nil {
		client.CloseTab(tab)
	}
}

// SaveTableRows asks where to save all rows of a selection, in format. It returns the name of
// the file, which is empty when the user chose no place.
//
//	name, err := service.SaveTableRows(ctx, id, orders, selection, mysql.CSVFile)
func (d *DatabaseService) SaveTableRows(
	ctx context.Context, id database.ID, ref mysql.TableRef, selection mysql.Selection, format mysql.FileFormat,
) (string, error) {
	return withDatabase(ctx, d, id, 0, func(ctx context.Context, client databaseClient) (string, error) {
		return d.saveFile(ref.Name, format, func(file io.Writer) error {
			return client.SaveRows(ctx, ref, selection, format, file)
		})
	})
}

// SaveQueryRows is SaveTableRows for all rows of the last statement of a query, which
// runs again.
//
//	name, err := service.SaveQueryRows(ctx, id, "query-1", query, mysql.JSONFile)
func (d *DatabaseService) SaveQueryRows(
	ctx context.Context, id database.ID, tab mysql.TabID, query mysql.Query, format mysql.FileFormat,
) (string, error) {
	return withDatabase(ctx, d, id, 0, func(ctx context.Context, client databaseClient) (string, error) {
		return d.saveFile("query", format, func(file io.Writer) error {
			return client.SaveResult(ctx, tab, query, format, file)
		})
	})
}

// ChooseDatabaseCertificate asks for a certificate file, and returns its path or nothing.
//
//	path, err := service.ChooseDatabaseCertificate()
func (d *DatabaseService) ChooseDatabaseCertificate() (string, error) {
	path, err := d.dialogs.chooseCertificate()
	if err != nil {
		return "", &CodedError{Code: codeDatabaseDialog, Detail: err.Error()}
	}
	return path, nil
}

// saveFile returns the name of the file, or nothing when the user chose no place.
func (d *DatabaseService) saveFile(
	name string, format mysql.FileFormat, write func(io.Writer) error,
) (string, error) {
	target, err := d.dialogs.chooseTarget(localName(filepath.Base(name + "." + string(format))))
	if err != nil {
		return "", &CodedError{Code: codeDatabaseDialog, Detail: err.Error()}
	}
	if target == "" {
		return "", nil
	}
	if err := writeWhole(target, write); err != nil {
		return "", err
	}
	return filepath.Base(target), nil
}

// writeWhole leaves a file that is there alone until the new one is complete.
func writeWhole(target string, write func(io.Writer) error) error {
	part, err := os.CreateTemp(filepath.Dir(target), ".pegasus-*.part")
	if err != nil {
		return &CodedError{Code: codeDatabaseFile, Detail: err.Error()}
	}
	defer func() { _ = os.Remove(part.Name()) }() // gone already when it was renamed
	written := write(part)
	if err := part.Close(); err != nil && written == nil {
		return &CodedError{Code: codeDatabaseFile, Detail: err.Error()}
	}
	if written != nil {
		return written
	}
	if err := os.Rename(part.Name(), target); err != nil {
		return &CodedError{Code: codeDatabaseFile, Detail: err.Error()}
	}
	return nil
}
