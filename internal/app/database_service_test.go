package app

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/database"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mysql"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault/vaulttest"
)

// FakeDatabaseClient answers with Err, or with one database and one table. It embeds the
// interface, so a call that no test expects panics.
type FakeDatabaseClient struct {
	databaseClient
	Err        error
	IsReadOnly bool
	Stopped    []mysql.TabID
	ClosedTabs []mysql.TabID
	Applied    []mysql.Change
	// Read are the queries of agents. Reading makes them hang, and is closed by the first.
	Read    []mysql.Query
	Reading chan struct{}
	// Result is what a query gives.
	Result mysql.Result
}

func (f *FakeDatabaseClient) Server() mysql.Server {
	return mysql.Server{Product: "MySQL", Version: "8.4"}
}
func (f *FakeDatabaseClient) SetReadOnly(isReadOnly bool) { f.IsReadOnly = isReadOnly }

func (f *FakeDatabaseClient) Databases(context.Context) ([]string, error) {
	return []string{"shop"}, f.Err
}

func (f *FakeDatabaseClient) Tables(_ context.Context, name string) ([]mysql.TableSummary, error) {
	return []mysql.TableSummary{{Name: name + "_orders", Rows: 2}}, f.Err
}

func (f *FakeDatabaseClient) Table(context.Context, mysql.TableRef) (mysql.Table, error) {
	return mysql.Table{Key: []string{"id"}}, f.Err
}

func (f *FakeDatabaseClient) CreateStatement(_ context.Context, ref mysql.TableRef) (string, error) {
	return "CREATE TABLE " + ref.Name, f.Err
}

func (f *FakeDatabaseClient) Rows(context.Context, mysql.TableRef, mysql.Selection, int) (mysql.Page, error) {
	return mysql.Page{HasMore: true}, f.Err
}

func (f *FakeDatabaseClient) Count(context.Context, mysql.TableRef, mysql.Selection) (int64, error) {
	return 240, f.Err
}

func (f *FakeDatabaseClient) Preview(context.Context, mysql.TableRef, []mysql.Change) ([]string, error) {
	return []string{"DELETE"}, f.Err
}

func (f *FakeDatabaseClient) Apply(_ context.Context, _ mysql.TableRef, changes []mysql.Change) error {
	f.Applied = changes
	return f.Err
}

func (f *FakeDatabaseClient) Run(_ context.Context, _ mysql.TabID, query mysql.Query) (mysql.Result, error) {
	result := f.Result
	result.Statements = len(query.Text)
	return result, f.Err
}

func (f *FakeDatabaseClient) Stop(_ context.Context, tab mysql.TabID) {
	f.Stopped = append(f.Stopped, tab)
}
func (f *FakeDatabaseClient) CloseTab(tab mysql.TabID) { f.ClosedTabs = append(f.ClosedTabs, tab) }

func (f *FakeDatabaseClient) SaveRows(_ context.Context, _ mysql.TableRef, _ mysql.Selection, format mysql.FileFormat, to io.Writer) error {
	_, _ = io.WriteString(to, string(format)+" of a table")
	return f.Err
}

func (f *FakeDatabaseClient) SaveResult(_ context.Context, _ mysql.TabID, _ mysql.Query, format mysql.FileFormat, to io.Writer) error {
	_, _ = io.WriteString(to, string(format)+" of a query")
	return f.Err
}

// FakeDatabaseOpener lets in whoever has Password, and records what it closed.
type FakeDatabaseOpener struct {
	Password vault.Secret
	Client   *FakeDatabaseClient
	// Hang makes it wait for the end of its context, as a server that does not answer.
	Hang   chan struct{}
	Ended  chan struct{}
	Closed int
}

func (f *FakeDatabaseOpener) openDatabase(
	ctx context.Context, _ database.Details, password vault.Secret,
) (databaseLink, error) {
	if f.Hang != nil {
		close(f.Hang)
		<-ctx.Done()
		return databaseLink{}, &mysql.Failure{Kind: mysql.Stopped}
	}
	if password != f.Password {
		return databaseLink{}, &mysql.Failure{Kind: mysql.LoginRefused}
	}
	return databaseLink{client: f.Client, ended: f.Ended, close: func() { f.Closed++ }}, nil
}

// FakeDatabaseDialogs answers every question with Path, and keeps the names it was offered.
type FakeDatabaseDialogs struct {
	Path    string
	Offered []string
}

func (f *FakeDatabaseDialogs) chooseTarget(name string) (string, error) {
	f.Offered = append(f.Offered, name)
	return f.Path, nil
}

func (f *FakeDatabaseDialogs) chooseCertificate() (string, error) { return f.Path, nil }

func (d *databaseDesk) withHistory(history queryHistory) *databaseDesk {
	d.DatabaseService.withHistory(history)
	return d
}

type databaseDesk struct {
	*DatabaseService
	opener  *FakeDatabaseOpener
	keyring *vaulttest.FakeSecretStore
	dialogs *FakeDatabaseDialogs
	events  chan DatabaseEnded
	saved   database.Connection
}

func reportsDatabase() database.Details {
	return database.Details{
		Name: "reports", Engine: database.MySQL, Reach: database.Directly, Address: "mysql.example.com", Port: 3306,
		Encryption: database.Verified, User: "app", ReadOnly: true,
	}
}

func newDatabaseDesk(t *testing.T) *databaseDesk {
	t.Helper()
	storage := sqlitedb.New(filepath.Join(t.TempDir(), "a.db"), host.Migrations(), database.Migrations())
	t.Cleanup(func() { _ = storage.Close() })
	desk := &databaseDesk{
		opener:  &FakeDatabaseOpener{Password: "s3cret", Client: &FakeDatabaseClient{}, Ended: make(chan struct{})},
		keyring: vaulttest.NewFakeSecretStore(), dialogs: &FakeDatabaseDialogs{}, events: make(chan DatabaseEnded, 1),
	}
	connections := database.NewRepository(storage)
	emit := func(_ string, data ...any) bool {
		ended, isEnded := data[0].(DatabaseEnded)
		desk.events <- ended
		return isEnded
	}
	desk.DatabaseService = NewDatabaseService(
		connections, database.NewPasswords(connections, desk.keyring), desk.opener, desk.dialogs, emit)
	t.Cleanup(func() { _ = desk.ServiceShutdown() })
	saved, err := desk.SaveDatabaseConnection(t.Context(), "", reportsDatabase(), true)
	if err != nil {
		t.Fatal(err)
	}
	desk.saved = saved
	return desk
}

func (d *databaseDesk) connect(t *testing.T) {
	t.Helper()
	typed := vault.Secret("s3cret")
	opened, err := d.ConnectDatabase(t.Context(), d.saved.ID, &typed, true)
	if err != nil || opened.Server.Version != "8.4" || !reflect.DeepEqual(opened.Databases, []string{"shop"}) {
		t.Fatalf("ConnectDatabase() = %+v, %v", opened, err)
	}
}

func databaseCode(err error) ErrorCode {
	var coded *CodedError
	if !errors.As(err, &coded) {
		return ""
	}
	return coded.Code
}

func TestADatabasePasswordIsSavedOnceItWorked(t *testing.T) {
	desk := newDatabaseDesk(t)
	if _, err := desk.ConnectDatabase(t.Context(), desk.saved.ID, nil, false); databaseCode(err) != codeDatabasePasswordNeeded {
		t.Errorf("ConnectDatabase() without a password: %v", err)
	}
	wrong := vault.Secret("wrong")
	_, err := desk.ConnectDatabase(t.Context(), desk.saved.ID, &wrong, true)
	if databaseCode(err) != "database.login_refused" || len(desk.keyring.Values()) != 0 {
		t.Errorf("ConnectDatabase() with a wrong password: %v, %d saved", err, len(desk.keyring.Values()))
	}
	desk.connect(t)
	if _, err := desk.ConnectDatabase(t.Context(), desk.saved.ID, nil, false); err != nil || desk.opener.Closed != 1 {
		t.Errorf("ConnectDatabase() with the saved password: %v, %d closed", err, desk.opener.Closed)
	}
}

func TestAKeyringThatFailsDoesNotEndTheConnection(t *testing.T) {
	desk := newDatabaseDesk(t)
	desk.keyring.FailWith(vault.ErrLocked)
	typed := vault.Secret("s3cret")
	opened, err := desk.ConnectDatabase(t.Context(), desk.saved.ID, &typed, true)
	if err != nil || opened.PasswordProblem == nil || opened.PasswordProblem.Code != "credentials.keyring_locked" {
		t.Errorf("ConnectDatabase() = %+v, %v; want the keyring named", opened, err)
	}
}

func TestADatabasePasswordIsNotSentElsewhere(t *testing.T) {
	desk := newDatabaseDesk(t)
	desk.connect(t)
	elsewhere := reportsDatabase()
	elsewhere.Address = "evil.example.com"
	_, err := desk.TestDatabaseConnection(t.Context(), desk.saved.ID, elsewhere, nil)
	if databaseCode(err) != codeDatabasePasswordNeeded {
		t.Errorf("TestDatabaseConnection() elsewhere: %v", err)
	}
	if _, err := desk.TestDatabaseConnection(t.Context(), desk.saved.ID, reportsDatabase(), nil); err != nil {
		t.Errorf("TestDatabaseConnection() error = %v", err)
	}
	changed, err := desk.SaveDatabaseConnection(t.Context(), desk.saved.ID, elsewhere, true)
	if err != nil || changed.HasPassword || len(desk.keyring.Values()) != 0 {
		t.Errorf("SaveDatabaseConnection() = %+v, %v; want the password forgotten", changed, err)
	}
	if _, err := desk.DatabaseNames(t.Context(), desk.saved.ID); databaseCode(err) != codeDatabaseNotConnected {
		t.Errorf("DatabaseNames() after a change: %v", err)
	}
}

func TestADatabaseConnectionIsRemovedWithItsPassword(t *testing.T) {
	desk := newDatabaseDesk(t)
	desk.connect(t)
	if err := desk.DeleteDatabaseConnection(t.Context(), desk.saved.ID); err != nil {
		t.Fatal(err)
	}
	left, err := desk.ListDatabaseConnections(t.Context())
	if err != nil || len(left) != 0 || len(desk.keyring.Values()) != 0 || desk.opener.Closed != 1 {
		t.Errorf("left: %v, %v, %d passwords, %d closed", left, err, len(desk.keyring.Values()), desk.opener.Closed)
	}
}

func TestAConnectionBeingOpenedCanBeCancelled(t *testing.T) {
	desk := newDatabaseDesk(t)
	desk.opener.Hang = make(chan struct{})
	ended := make(chan error)
	go func() {
		typed := vault.Secret("s3cret")
		_, err := desk.ConnectDatabase(context.Background(), desk.saved.ID, &typed, false)
		ended <- err
	}()
	<-desk.opener.Hang
	desk.DisconnectDatabase(desk.saved.ID)
	if err := <-ended; databaseCode(err) != "database.stopped" {
		t.Errorf("ConnectDatabase() error = %v, want database.stopped", err)
	}
}

func TestAConnectionThatEndsIsAnnouncedOnce(t *testing.T) {
	desk := newDatabaseDesk(t)
	desk.connect(t)
	close(desk.opener.Ended)
	if ended := <-desk.events; ended.ConnectionID != desk.saved.ID {
		t.Errorf("announced %q, want %q", ended.ConnectionID, desk.saved.ID)
	}
	if _, err := desk.DatabaseNames(t.Context(), desk.saved.ID); databaseCode(err) != codeDatabaseNotConnected {
		t.Errorf("DatabaseNames() error = %v", err)
	}
	desk.opener.Ended = make(chan struct{})
	desk.connect(t)
	desk.DisconnectDatabase(desk.saved.ID)
	_ = desk.ServiceShutdown()
	if len(desk.events) != 0 {
		t.Error("a connection that the user ended was announced")
	}
}

func TestReadOnlyIsSavedAndApplied(t *testing.T) {
	desk := newDatabaseDesk(t)
	desk.connect(t)
	for _, isReadOnly := range []bool{false, true} {
		if err := desk.SetDatabaseReadOnly(t.Context(), desk.saved.ID, isReadOnly); err != nil {
			t.Fatal(err)
		}
		saved, err := desk.ListDatabaseConnections(t.Context())
		if err != nil || saved[0].ReadOnly != isReadOnly || desk.opener.Client.IsReadOnly != isReadOnly {
			t.Errorf("SetDatabaseReadOnly(%t): saved %+v, %v", isReadOnly, saved, err)
		}
	}
}

func TestTheDatabaseServiceReachesTheOpenConnection(t *testing.T) {
	desk := newDatabaseDesk(t)
	desk.connect(t)
	ctx, id, orders := t.Context(), desk.saved.ID, mysql.TableRef{Database: "shop", Name: "orders"}
	calls := map[string]func() error{
		"tables":  func() error { _, err := desk.DatabaseTables(ctx, id, "shop"); return err },
		"table":   func() error { _, err := desk.DatabaseTable(ctx, id, orders); return err },
		"create":  func() error { _, err := desk.TableCreateStatement(ctx, id, orders); return err },
		"rows":    func() error { _, err := desk.TableRows(ctx, id, orders, mysql.Selection{}, 0); return err },
		"count":   func() error { _, err := desk.CountTableRows(ctx, id, orders, mysql.Selection{}); return err },
		"preview": func() error { _, err := desk.PreviewTableChanges(ctx, id, orders, nil); return err },
		"apply":   func() error { return desk.ApplyTableChanges(ctx, id, orders, nil) },
		"run":     func() error { _, err := desk.RunDatabaseQuery(ctx, id, "q", mysql.Query{}); return err },
	}
	for name, call := range calls {
		desk.opener.Client.Err = nil
		if err := call(); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		desk.opener.Client.Err = &mysql.Failure{Kind: mysql.ConnectionLost}
		if err := call(); databaseCode(err) != "database.connection_lost" {
			t.Errorf("%s of a lost connection: %v", name, err)
		}
	}
	if err := desk.StopDatabaseQuery(ctx, id, "q"); err != nil || len(desk.opener.Client.Stopped) != 1 {
		t.Errorf("StopDatabaseQuery() error = %v", err)
	}
	if desk.CloseDatabaseQuery(id, "q"); len(desk.opener.Client.ClosedTabs) != 1 {
		t.Error("CloseDatabaseQuery() did not close the tab")
	}
}

func TestRowsAreSavedOnlyWhenComplete(t *testing.T) {
	desk := newDatabaseDesk(t)
	desk.connect(t)
	ctx, id, orders := t.Context(), desk.saved.ID, mysql.TableRef{Database: "shop", Name: "orders"}
	if saved, err := desk.SaveTableRows(ctx, id, orders, mysql.Selection{}, mysql.JSONFile); saved != "" || err != nil {
		t.Errorf("SaveTableRows() without a place = %q, %v", saved, err)
	}
	desk.dialogs.Path = filepath.Join(t.TempDir(), "mine.json")
	if saved, err := desk.SaveTableRows(ctx, id, orders, mysql.Selection{}, mysql.JSONFile); saved != "mine.json" || err != nil {
		t.Errorf("SaveTableRows() = %q, %v", saved, err)
	}
	desk.opener.Client.Err = &mysql.Failure{Kind: mysql.ConnectionLost}
	if saved, err := desk.SaveQueryRows(ctx, id, "q", mysql.Query{}, mysql.CSVFile); saved != "" || err == nil {
		t.Errorf("SaveQueryRows() of a lost connection = %q, %v", saved, err)
	}
	content, err := os.ReadFile(desk.dialogs.Path)
	files, _ := os.ReadDir(filepath.Dir(desk.dialogs.Path))
	if err != nil || string(content) != "json of a table" || len(files) != 1 {
		t.Errorf("the file holds %q, %v, among %d files", content, err, len(files))
	}
	if want := []string{"orders.json", "orders.json", "query.csv"}; !reflect.DeepEqual(desk.dialogs.Offered, want) {
		t.Errorf("the names offered are %v, want %v", desk.dialogs.Offered, want)
	}
	if path, err := desk.ChooseDatabaseCertificate(); err != nil || path != desk.dialogs.Path {
		t.Errorf("ChooseDatabaseCertificate() = %q, %v", path, err)
	}
}
