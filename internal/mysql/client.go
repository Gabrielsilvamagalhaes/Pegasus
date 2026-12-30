// Package mysql is the client of a MySQL server for the user: it reads tables, runs
// queries and applies changes to rows. MariaDB works too, as far as it is the same.
// It is the only package that imports the MySQL driver.
package mysql

import (
	"context"
	"database/sql"
	"net"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	driverlib "github.com/go-sql-driver/mysql"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

const (
	// idleConnections stay open for the next thing the user looks at.
	idleConnections = 2
	idleTime        = 5 * time.Minute
	defaultCharset  = "utf8mb4"
)

// DialFunc opens the TCP connection to the server, such as through an SSH connection.
//
//	dial := func(ctx context.Context, _, _ string) (net.Conn, error) { return tunnel.DialTCP(ctx, endpoint) }
type DialFunc func(ctx context.Context, network, address string) (net.Conn, error)

// Settings say how to log in.
//
//	settings := mysql.Settings{Address: "127.0.0.1", Port: 3306, User: "app", Password: password}
type Settings struct {
	Address  string
	Port     int
	User     string
	Password vault.Secret
	// Database is empty for all that the user can see.
	Database   string
	Protection Protection
	// Certificate is the PEM file of OwnCertificate.
	Certificate string
	ReadOnly    bool
}

func (s Settings) endpoint() string { return net.JoinHostPort(s.Address, strconv.Itoa(s.Port)) }

// Server says what answered.
//
//	fmt.Println(server.Product, server.Version) // MySQL 8.4
type Server struct {
	// Product is MySQL or MariaDB.
	Product string `json:"product"`
	// Version is its first two numbers.
	Version string `json:"version"`
}

// Client is a connection to one server. It opens more than one of the network, as the
// user can look at a table while a query runs. It is safe for concurrent use.
//
//	client, err := mysql.Open(ctx, settings, dial)
//	defer client.Close()
type Client struct {
	pool     *sql.DB
	server   Server
	settings Settings
	readOnly atomic.Bool

	mutex  sync.Mutex
	tables map[TableRef]Table
	tabs   map[TabID]*queryTab
}

// Open logs in and returns once the server answered. It fails with a *Failure.
//
//	client, err := mysql.Open(ctx, settings, dial)
func Open(ctx context.Context, settings Settings, dial DialFunc) (*Client, error) {
	config, err := driverConfig(settings, dial)
	if err != nil {
		return nil, err
	}
	connector, err := driverlib.NewConnector(config)
	if err != nil {
		return nil, err
	}
	pool := sql.OpenDB(connector)
	pool.SetMaxIdleConns(idleConnections)
	pool.SetConnMaxIdleTime(idleTime)
	client := &Client{pool: pool, settings: settings, tables: map[TableRef]Table{}, tabs: map[TabID]*queryTab{}}
	client.readOnly.Store(settings.ReadOnly)
	var version string
	if err := pool.QueryRowContext(ctx, `SELECT VERSION()`).Scan(&version); err != nil {
		_ = pool.Close()
		return nil, with(openingFailure(err, settings.endpoint()), "user", settings.User)
	}
	client.server = serverOf(version)
	return client, nil
}

func driverConfig(settings Settings, dial DialFunc) (*driverlib.Config, error) {
	config := driverlib.NewConfig()
	config.Net, config.Addr, config.DBName = "tcp", settings.endpoint(), settings.Database
	config.User, config.Passwd = settings.User, string(settings.Password)
	// Rows that match count, or a value that was already there would look like a lost row.
	config.ClientFoundRows, config.InterpolateParams = true, true
	config.Logger = &driverlib.NopLogger{}
	config.DialFunc = func(ctx context.Context, network, address string) (net.Conn, error) {
		connection, err := dial(ctx, network, address)
		if err != nil {
			return nil, &dialError{cause: err}
		}
		return connection, nil
	}
	if err := protect(config, settings); err != nil {
		return nil, err
	}
	return config, config.Apply(driverlib.Charset(defaultCharset, ""))
}

// serverOf reads what VERSION() says, such as "8.4.7" or "10.11.6-MariaDB-1".
func serverOf(version string) Server {
	product := "MySQL"
	if strings.Contains(version, "MariaDB") {
		product = "MariaDB"
	}
	number, _, _ := strings.Cut(version, "-")
	if parts := strings.SplitN(number, ".", 3); len(parts) > 2 {
		number = parts[0] + "." + parts[1]
	}
	return Server{Product: product, Version: number}
}

// Server returns what answered when the client logged in.
//
//	version := client.Server().Version
func (c *Client) Server() Server { return c.server }

// SetReadOnly makes the client refuse whatever changes data, or allow it again. What
// already runs goes on.
//
//	client.SetReadOnly(true)
func (c *Client) SetReadOnly(isReadOnly bool) { c.readOnly.Store(isReadOnly) }

// Close ends the connection and whatever still runs on it.
//
//	defer client.Close()
func (c *Client) Close() {
	c.mutex.Lock()
	tabs := c.tabs
	c.tabs = map[TabID]*queryTab{}
	c.mutex.Unlock()
	for _, tab := range tabs {
		tab.drop()
	}
	_ = c.pool.Close()
}
