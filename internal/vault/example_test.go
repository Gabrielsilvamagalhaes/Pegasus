package vault_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault/vaulttest"
)

func ExampleNewHostSecrets() {
	dir, err := os.MkdirTemp("", "pegasus")
	if err != nil {
		return
	}
	defer func() { _ = os.RemoveAll(dir) }()
	database := sqlitedb.New(filepath.Join(dir, "example.db"), host.Migrations())
	defer func() { _ = database.Close() }()
	ctx := context.Background()
	saved, err := host.NewRepository(database).Create(ctx, host.Details{
		Name: "web-1", Address: "203.0.113.7", Port: host.DefaultPort, User: "deploy",
	})
	if err != nil {
		return
	}
	// The application passes vault.NewKeyring() in place of the fake.
	secrets := vault.NewHostSecrets(host.NewSecretRefs(database), vaulttest.NewFakeSecretStore())
	err = secrets.Save(ctx, saved.ID, host.PasswordSecret, "s3cret")
	secret, _ := secrets.Read(ctx, saved.ID, host.PasswordSecret)
	fmt.Println(secret, len(string(secret)), err)
	// Output: [redacted] 6 <nil>
}
