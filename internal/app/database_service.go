package app

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/database"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mysql"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

// Failure codes of this service, translated under errors in locales/en/database.json. The
// others come from the packages database, mysql, session and vault.
const (
	codeDatabaseUnknown        ErrorCode = "database.unknown"
	codeDatabaseNotConnected   ErrorCode = "database.not_connected"
	codeDatabasePasswordNeeded ErrorCode = "database.password_needed"
	codeDatabaseDialog         ErrorCode = "database.dialog"
	codeDatabaseFile           ErrorCode = "database.file"
)

const (
	// databaseLoginLimit is for MySQL alone: the user may take long to answer for SSH.
	databaseLoginLimit = 20 * time.Second
	databaseReadLimit  = 40 * time.Second
	databaseApplyLimit = 2 * time.Minute
)

// databaseEnded is the event about a connection that ended on its own.
const databaseEnded = "database:ended"

// DatabaseEnded says which connection ended on its own.
//
//	emit("database:ended", DatabaseEnded{ConnectionID: id})
type DatabaseEnded struct {
	ConnectionID database.ID `json:"connectionId"`
}

// DatabaseOpened is what the user gets to see of a new connection.
//
//	opened, err := service.ConnectDatabase(ctx, id, nil, false)
type DatabaseOpened struct {
	Server    mysql.Server `json:"server"`
	Databases []string     `json:"databases"`
	// PasswordProblem is why the keyring did not take the password. The connection works.
	PasswordProblem *CodedError `json:"passwordProblem"`
}

// DatabaseService is the user's access to databases. What agents get of it is in
// agentDatabases.
//
//	service := NewDatabaseService(connections, passwords, opener, dialogs, emit)
type DatabaseService struct {
	connections *database.Repository
	passwords   *database.Passwords
	opener      databaseOpener
	dialogs     databaseDialogs
	open        *openDatabases
	// agents hears of changes that end what agents do. It is nil without agents.
	agents *agentDatabases
	// history is nil where what runs is not remembered.
	history queryHistory
}

// NewDatabaseService returns the service over the saved connections.
//
//	application.NewService(deps.databases)
func NewDatabaseService(
	connections *database.Repository, passwords *database.Passwords, opener databaseOpener, dialogs databaseDialogs,
	emit func(string, ...any) bool,
) *DatabaseService {
	ended := func(id database.ID) { emit(databaseEnded, DatabaseEnded{ConnectionID: id}) }
	return &DatabaseService{
		connections: connections, passwords: passwords, opener: opener, dialogs: dialogs, open: newOpenDatabases(ended),
	}
}

// ListDatabaseConnections returns the saved connections by name.
//
//	saved, err := service.ListDatabaseConnections(ctx)
func (d *DatabaseService) ListDatabaseConnections(ctx context.Context) ([]database.Connection, error) {
	return databaseCoded(d.connections.List(ctx))
}

// SaveDatabaseConnection saves a new connection, or changes the one with that ID and ends
// it. The saved password goes when keepsPassword is false, and when the change would send
// it somewhere else.
//
//	saved, err := service.SaveDatabaseConnection(ctx, "", details, true)
func (d *DatabaseService) SaveDatabaseConnection(
	ctx context.Context, id database.ID, details database.Details, keepsPassword bool,
) (database.Connection, error) {
	if id == "" {
		return databaseCoded(d.connections.Create(ctx, details))
	}
	before, err := d.connections.Get(ctx, id)
	if err != nil {
		return databaseCoded(before, err)
	}
	if err := details.Validate(); err != nil {
		return databaseCoded(before, err)
	}
	if !keepsPassword || !before.SameLogin(details) {
		if err := d.passwords.Forget(ctx, id); err != nil {
			return databaseCoded(before, err)
		}
	}
	d.open.end(id)
	defer d.tellAgents(id)
	return databaseCoded(d.connections.Update(ctx, id, details))
}

func (d *DatabaseService) tellAgents(id database.ID) {
	if d.agents != nil {
		d.agents.connectionChanged(id)
	}
}

// DeleteDatabaseConnection ends a connection, and removes it with its password.
//
//	err := service.DeleteDatabaseConnection(ctx, id)
func (d *DatabaseService) DeleteDatabaseConnection(ctx context.Context, id database.ID) error {
	d.open.end(id)
	if err := d.passwords.Forget(ctx, id); err != nil {
		return codeError(err, databaseFailureCode)
	}
	err := d.connections.Delete(ctx, id)
	d.tellAgents(id)
	if err != nil {
		return codeError(err, databaseFailureCode)
	}
	return nil
}

// SetDatabaseReadOnly makes a connection refuse changes, or take them, now and the next
// time it opens.
//
//	err := service.SetDatabaseReadOnly(ctx, id, true)
func (d *DatabaseService) SetDatabaseReadOnly(ctx context.Context, id database.ID, isReadOnly bool) error {
	if err := d.connections.SetReadOnly(ctx, id, isReadOnly); err != nil {
		return codeError(err, databaseFailureCode)
	}
	if client, err := d.open.client(id); err == nil {
		client.SetReadOnly(isReadOnly)
	}
	return nil
}

// ConnectDatabase opens a saved connection, in place of the one it had. Without a password
// it takes the saved one, and fails with database.password_needed when there is none. It
// saves a password that was typed once MySQL accepted it, if remembers says so.
//
//	opened, err := service.ConnectDatabase(ctx, id, &typed, true)
func (d *DatabaseService) ConnectDatabase(
	ctx context.Context, id database.ID, password *vault.Secret, remembers bool,
) (DatabaseOpened, error) {
	saved, err := d.connections.Get(ctx, id)
	if err != nil {
		return databaseCoded(DatabaseOpened{}, err)
	}
	link, err := d.open.connect(ctx, id, func(ctx context.Context) (databaseLink, error) {
		return d.openLink(ctx, saved, password)
	})
	if err != nil {
		return databaseCoded(DatabaseOpened{}, err)
	}
	slog.Info("database_connected", "connection_id", id, "engine", saved.Engine, "reach", saved.Reach)
	opened := DatabaseOpened{Server: link.client.Server()}
	if password != nil && remembers {
		opened.PasswordProblem = d.remember(ctx, id, *password)
	}
	opened.Databases, err = d.DatabaseNames(ctx, id)
	return opened, err
}

func (d *DatabaseService) remember(ctx context.Context, id database.ID, password vault.Secret) *CodedError {
	err := d.passwords.Save(ctx, id, password)
	if err == nil {
		return nil
	}
	slog.Warn("database_password_not_saved", "connection_id", id, "error", err.Error())
	return codeError(err, databaseFailureCode)
}

// openLink opens a connection with a password that was typed, or the saved one.
func (d *DatabaseService) openLink(
	ctx context.Context, saved database.Connection, typed *vault.Secret,
) (databaseLink, error) {
	if typed != nil {
		return d.opener.openDatabase(ctx, saved.Details, *typed)
	}
	password, err := d.passwords.Read(ctx, saved.ID)
	if errors.Is(err, vault.ErrNotFound) {
		return databaseLink{}, &CodedError{Code: codeDatabasePasswordNeeded, Detail: err.Error()}
	}
	if err != nil {
		return databaseLink{}, err
	}
	return d.opener.openDatabase(ctx, saved.Details, password)
}

// TestDatabaseConnection logs in as a form says, and leaves. id is empty for a connection
// that was not saved yet. Without a password it takes the one of id, but only for the
// login that was saved with it.
//
//	server, err := service.TestDatabaseConnection(ctx, id, details, nil)
func (d *DatabaseService) TestDatabaseConnection(
	ctx context.Context, id database.ID, details database.Details, password *vault.Secret,
) (mysql.Server, error) {
	if err := details.Validate(); err != nil {
		return databaseCoded(mysql.Server{}, err)
	}
	if password == nil {
		before, err := d.connections.Get(ctx, id)
		if err != nil || !before.SameLogin(details) {
			return mysql.Server{}, &CodedError{Code: codeDatabasePasswordNeeded, Detail: "expected a typed password"}
		}
	}
	link, err := d.openLink(ctx, database.Connection{ID: id, Details: details}, password)
	if err != nil {
		return databaseCoded(mysql.Server{}, err)
	}
	defer link.close()
	return link.client.Server(), nil
}

// DisconnectDatabase ends a connection, also one that is still being opened.
//
//	service.DisconnectDatabase(id)
func (d *DatabaseService) DisconnectDatabase(id database.ID) { d.open.end(id) }

// ServiceShutdown ends every connection when the application quits. Wails calls it.
//
//	err := service.ServiceShutdown()
func (d *DatabaseService) ServiceShutdown() error {
	if d.agents != nil {
		d.agents.links.endAll()
	}
	d.open.endAll()
	return nil
}

func databaseCoded[T any](result T, err error) (T, error) {
	if err != nil {
		var none T
		return none, codeError(err, databaseFailureCode)
	}
	return result, nil
}

// databaseFailureCode covers what carries no code of its own. The way there can fail as a
// terminal does.
func databaseFailureCode(err error) ErrorCode {
	if code := terminalFailureCode(err); code != codeTerminalFailure {
		return code
	}
	return codeDatabaseUnknown
}
