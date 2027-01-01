package database_test

import (
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/database"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault/vaulttest"
)

type stores struct {
	storage     *sqlitedb.Database
	hosts       *host.Repository
	connections *database.Repository
	passwords   *database.Passwords
	keyring     *vaulttest.FakeSecretStore
	hostID      host.ID
}

func openStores(t *testing.T) stores {
	t.Helper()
	storage := sqlitedb.New(filepath.Join(t.TempDir(), "a.db"), host.Migrations(), database.Migrations())
	t.Cleanup(func() { _ = storage.Close() })
	hosts, connections := host.NewRepository(storage), database.NewRepository(storage)
	saved, err := hosts.Create(t.Context(), host.Details{Name: "db-primary", Address: "db", Port: 22, User: "me"})
	if err != nil {
		t.Fatal(err)
	}
	keyring := vaulttest.NewFakeSecretStore()
	return stores{storage, hosts, connections, database.NewPasswords(connections, keyring), keyring, saved.ID}
}

func (s stores) storefront() database.Details {
	return database.Details{
		Name: "storefront", Engine: database.MySQL, Reach: database.ThroughServer, HostID: s.hostID,
		Address: "127.0.0.1", Port: 3306, Encryption: database.Unencrypted, User: "app", ReadOnly: true,
	}
}

func direct() database.Details {
	return database.Details{
		Name: "reports", Engine: database.MySQL, Reach: database.Directly, Address: "mysql.example.com", Port: 3306,
		Encryption: database.Verified, User: "app", Database: "shop",
	}
}

func TestConnectionsAreSavedChangedAndRemoved(t *testing.T) {
	saved := openStores(t)
	typed := saved.storefront()
	typed.Name, typed.Encryption, typed.Certificate = " storefront ", database.OwnCertificate, "/unused.pem"
	first, err := saved.connections.Create(t.Context(), typed)
	if err != nil || first.Details != saved.storefront() || first.HasPassword {
		t.Fatalf("Create() = %+v, %v; want %+v", first, err, saved.storefront())
	}
	second, err := saved.connections.Create(t.Context(), direct())
	if err != nil {
		t.Fatal(err)
	}
	if err := saved.connections.SetReadOnly(t.Context(), first.ID, false); err != nil {
		t.Fatal(err)
	}
	first.ReadOnly = false
	listed, err := saved.connections.List(t.Context())
	if err != nil || !reflect.DeepEqual(listed, []database.Connection{second, first}) {
		t.Errorf("List() = %+v, %v; want them by name", listed, err)
	}
	changed, err := saved.connections.Update(t.Context(), first.ID, direct())
	if err != nil || changed.Details != direct() {
		t.Errorf("Update() = %+v, %v; want %+v", changed, err, direct())
	}
	if err := saved.connections.Delete(t.Context(), first.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := saved.connections.Get(t.Context(), first.ID); !errors.Is(err, database.ErrNotFound) {
		t.Errorf("Get() error = %v, want ErrNotFound", err)
	}
}

func TestAConnectionOutlivesItsServer(t *testing.T) {
	saved := openStores(t)
	created, err := saved.connections.Create(t.Context(), saved.storefront())
	if err != nil {
		t.Fatal(err)
	}
	if err := saved.hosts.Delete(t.Context(), saved.hostID); err != nil {
		t.Fatal(err)
	}
	left, err := saved.connections.Get(t.Context(), created.ID)
	if err != nil || left.HostID != "" || left.Name != "storefront" {
		t.Errorf("Get() = %+v, %v; want the connection without a server", left, err)
	}
}

func TestInvalidDetailsAreRefused(t *testing.T) {
	saved := openStores(t)
	cases := map[string]func(*database.Details){
		"database.invalid_name":        func(d *database.Details) { d.Name = " " },
		"database.invalid_engine":      func(d *database.Details) { d.Engine = "oracle" },
		"database.invalid_reach":       func(d *database.Details) { d.Reach = "" },
		"database.invalid_server":      func(d *database.Details) { d.Reach = database.ThroughServer },
		"database.invalid_address":     func(d *database.Details) { d.Address = "app@db:3306" },
		"database.invalid_port":        func(d *database.Details) { d.Port = 0 },
		"database.invalid_user":        func(d *database.Details) { d.User = "" },
		"database.invalid_encryption":  func(d *database.Details) { d.Encryption = "maybe" },
		"database.invalid_certificate": func(d *database.Details) { d.Encryption = database.OwnCertificate },
	}
	for code, spoil := range cases {
		details := direct()
		spoil(&details)
		_, err := saved.connections.Create(t.Context(), details)
		var failure *database.Failure
		if !errors.As(err, &failure) || failure.FailureCode() != code || !errors.Is(err, database.ErrInvalid) {
			t.Errorf("Create() error = %v, want %s", err, code)
		}
	}
}

func TestPasswordsStayInTheKeyring(t *testing.T) {
	saved := openStores(t)
	created, err := saved.connections.Create(t.Context(), direct())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := saved.passwords.Read(t.Context(), created.ID); !errors.Is(err, vault.ErrNotFound) {
		t.Errorf("Read() error = %v, want ErrNotFound", err)
	}
	for _, typed := range []vault.Secret{"first", "s3cret"} {
		if err := saved.passwords.Save(t.Context(), created.ID, typed); err != nil {
			t.Fatal(err)
		}
	}
	read, err := saved.passwords.Read(t.Context(), created.ID)
	if err != nil || string(read) != "s3cret" || len(saved.keyring.Values()) != 1 {
		t.Errorf("Read() = %q, %v with %d entries", string(read), err, len(saved.keyring.Values()))
	}
	assertNotStored(t, saved, created.ID, "s3cret")
	if err := saved.passwords.Forget(t.Context(), created.ID); err != nil || len(saved.keyring.Values()) != 0 {
		t.Errorf("Forget() error = %v with %d entries left", err, len(saved.keyring.Values()))
	}
}

func assertNotStored(t *testing.T, saved stores, id database.ID, secret string) {
	t.Helper()
	handle, err := saved.storage.Handle(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	var ref string
	err = handle.QueryRowContext(t.Context(), `SELECT password_ref FROM database_connections WHERE id = ?`, id).Scan(&ref)
	if err != nil || ref == "" || strings.Contains(ref, secret) {
		t.Errorf("password_ref = %q, %v; want a random reference", ref, err)
	}
}

func TestAKeyringThatFailsLeavesNoReference(t *testing.T) {
	saved := openStores(t)
	created, err := saved.connections.Create(t.Context(), direct())
	if err != nil {
		t.Fatal(err)
	}
	saved.keyring.FailWith(vault.ErrLocked)
	if err := saved.passwords.Save(t.Context(), created.ID, "s3cret"); !errors.Is(err, vault.ErrLocked) {
		t.Errorf("Save() error = %v, want ErrLocked", err)
	}
	saved.keyring.FailWith(nil)
	if left, err := saved.connections.Get(t.Context(), created.ID); err != nil || left.HasPassword {
		t.Errorf("Get() = %+v, %v; want no password", left, err)
	}
}

func TestAPasswordIsForOneLogin(t *testing.T) {
	cases := map[string]struct {
		change func(*database.Details)
		same   bool
	}{
		"renamed":          {func(d *database.Details) { d.Name = "other" }, true},
		"another database": {func(d *database.Details) { d.Database = "" }, true},
		"another address":  {func(d *database.Details) { d.Address = "evil.example.com" }, false},
		"another user":     {func(d *database.Details) { d.User = "root" }, false},
		"no encryption":    {func(d *database.Details) { d.Encryption = database.Unencrypted }, false},
	}
	for name, one := range cases {
		changed := direct()
		one.change(&changed)
		if got := direct().SameLogin(changed); got != one.same {
			t.Errorf("%s: SameLogin() = %t, want %t", name, got, one.same)
		}
	}
}

func ExampleDetails_Validate() {
	err := database.Details{Name: "storefront", Engine: "oracle"}.Validate()
	fmt.Println(err)
	// Output: invalid database connection: "oracle": expected mysql
}

func TestAgentsAreLetInForEachConnection(t *testing.T) {
	saved := openStores(t)
	created, err := saved.connections.Create(t.Context(), direct())
	if err != nil || created.AgentAllowed || created.AgentReadsFreely {
		t.Fatalf("Create() = %+v, %v; want no access for agents", created, err)
	}
	cases := map[string]struct {
		details                 database.Details
		isAllowed, readsFreely  bool
		wantAllowed, wantFreely bool
	}{
		"a direct one can be read without a question": {direct(), true, true, true, true},
		"a direct one asks":                           {direct(), true, false, true, false},
		"nobody reads freely without access":          {direct(), false, true, false, false},
		"a server has a policy of its own":            {saved.storefront(), true, true, true, false},
	}
	for name, test := range cases {
		typed := test.details
		typed.AgentAllowed, typed.AgentReadsFreely = test.isAllowed, test.readsFreely
		changed, err := saved.connections.Update(t.Context(), created.ID, typed)
		if err != nil || changed.AgentAllowed != test.wantAllowed || changed.AgentReadsFreely != test.wantFreely {
			t.Errorf("%s: Update() = %+v, %v", name, changed, err)
		}
		if !changed.SameLogin(test.details) {
			t.Errorf("%s: the access of agents changed the login", name)
		}
	}
}
