//go:build integration

package integration

import (
	"context"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mysql"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

const (
	mysqlImage = "mysql:8.4"
	mysqlPort  = 3306
	// mysqlStartLimit covers the first start, which makes the files of the database.
	mysqlStartLimit = 3 * time.Minute
)

// MySQLPassword is the password of root in the container of StartMySQL.
//
//	settings := mysql.Settings{User: "root", Password: integration.MySQLPassword}
const MySQLPassword vault.Secret = "pegasus-test-only"

// MySQLServer is a running container with MySQL.
//
//	client := integration.StartMySQL(ctx, t, "").Open(t, settings)
type MySQLServer struct {
	container string
	// Endpoint is where it listens: on this computer, or as the SSH server sees it.
	Endpoint ssh.Endpoint
}

// StartMySQL runs MySQL for the test and returns once it answers. With a server it runs
// beside that one, which alone can reach it, on its 127.0.0.1.
//
//	database := integration.StartMySQL(t.Context(), t, server)
func StartMySQL(ctx context.Context, t testing.TB, beside *Server) *MySQLServer {
	t.Helper()
	network := []string{"--publish", fmt.Sprintf("127.0.0.1::%d", mysqlPort)}
	if beside != nil {
		network = []string{"--network", "container:" + beside.container}
	}
	started := &MySQLServer{
		container: runMySQL(ctx, t, network), Endpoint: ssh.Endpoint{Address: "127.0.0.1", Port: mysqlPort},
	}
	t.Cleanup(func() { started.end(t) })
	if beside == nil {
		started.Endpoint = started.published(ctx, t)
	}
	// The first start runs a server without a network, which does not count.
	check(t, waitAtMost(ctx, mysqlStartLimit, "MySQL to answer", func(ctx context.Context) error {
		_, err := docker(ctx, "exec", started.container, "mysqladmin", "--protocol=tcp", "--host=127.0.0.1",
			"--user=root", "--password="+string(MySQLPassword), "ping")
		return err
	}))
	return started
}

// runMySQL starts the container, which ends on its own as the one of Start does.
func runMySQL(ctx context.Context, t testing.TB, network []string) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(ctx, mysqlStartLimit) // the first run pulls the image
	defer cancel()
	arguments := append([]string{"run", "--detach", "--rm", "--label", imageName, "--entrypoint", "timeout",
		"--env", "MYSQL_ROOT_PASSWORD=" + string(MySQLPassword)}, network...)
	container, err := docker(ctx, append(arguments, mysqlImage,
		fmt.Sprintf("%.0f", containerLifetime.Seconds()), "docker-entrypoint.sh", "mysqld")...)
	check(t, err)
	return container
}

func (m *MySQLServer) end(t testing.TB) {
	ctx, cancel := context.WithTimeout(context.Background(), endLimit)
	defer cancel()
	if _, err := docker(ctx, "kill", m.container); err != nil && ctx.Err() == nil && !alreadyEnded(err) {
		t.Errorf("end the MySQL container: %v", err)
	}
}

func (m *MySQLServer) published(ctx context.Context, t testing.TB) ssh.Endpoint {
	t.Helper()
	published, err := docker(ctx, "port", m.container, strconv.Itoa(mysqlPort)+"/tcp")
	check(t, err)
	address, port, err := net.SplitHostPort(published)
	check(t, err)
	number, err := strconv.Atoi(port)
	check(t, err)
	return ssh.Endpoint{Address: address, Port: number}
}

// Certificate copies the certificate that vouches for the server to a file of the test.
//
//	settings.Certificate = database.Certificate(t.Context(), t)
func (m *MySQLServer) Certificate(ctx context.Context, t testing.TB) string {
	t.Helper()
	content, err := docker(ctx, "exec", m.container, "cat", "/var/lib/mysql/ca.pem")
	check(t, err)
	path := filepath.Join(t.TempDir(), "ca.pem")
	check(t, os.WriteFile(path, []byte(content), 0o600))
	return path
}

// Settings log in as root.
//
//	client, err := mysql.Open(ctx, database.Settings(), dial)
func (m *MySQLServer) Settings() mysql.Settings {
	return mysql.Settings{
		Address: m.Endpoint.Address, Port: m.Endpoint.Port, User: "root", Password: MySQLPassword,
		Protection: mysql.InsideSSH,
	}
}
