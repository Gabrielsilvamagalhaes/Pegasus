package app

import (
	"context"
	"io"
	"maps"
	"net"
	"slices"
	"sync"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/database"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mysql"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

// databaseClient is what the service does with an open connection. *mysql.Client
// implements it.
type databaseClient interface {
	Server() mysql.Server
	SetReadOnly(isReadOnly bool)
	Databases(ctx context.Context) ([]string, error)
	Tables(ctx context.Context, name string) ([]mysql.TableSummary, error)
	Table(ctx context.Context, ref mysql.TableRef) (mysql.Table, error)
	CreateStatement(ctx context.Context, ref mysql.TableRef) (string, error)
	Rows(ctx context.Context, ref mysql.TableRef, selection mysql.Selection, offset int) (mysql.Page, error)
	Count(ctx context.Context, ref mysql.TableRef, selection mysql.Selection) (int64, error)
	Preview(ctx context.Context, ref mysql.TableRef, changes []mysql.Change) ([]string, error)
	Apply(ctx context.Context, ref mysql.TableRef, changes []mysql.Change) error
	Run(ctx context.Context, tab mysql.TabID, query mysql.Query) (mysql.Result, error)
	ReadAll(ctx context.Context, tab mysql.TabID, query mysql.Query) (mysql.Result, error)
	Stop(ctx context.Context, tab mysql.TabID)
	CloseTab(tab mysql.TabID)
	SaveRows(ctx context.Context, ref mysql.TableRef, selection mysql.Selection, format mysql.FileFormat, to io.Writer) error
	SaveResult(ctx context.Context, tab mysql.TabID, query mysql.Query, format mysql.FileFormat, to io.Writer) error
	Close()
}

// databaseLink is an open connection with the way it goes.
type databaseLink struct {
	client databaseClient
	// ended is closed when the way is gone. It is nil for a connection without one of its own.
	ended <-chan struct{}
	close func()
}

// databaseOpener opens connections. databaseRoutes implements it.
type databaseOpener interface {
	openDatabase(ctx context.Context, details database.Details, password vault.Secret) (databaseLink, error)
}

// databaseRoutes reaches databases through saved hosts, and from this computer.
type databaseRoutes struct {
	tunnels *session.HostTunnels
	network *net.Dialer
}

func (r databaseRoutes) openDatabase(
	ctx context.Context, details database.Details, password vault.Secret,
) (databaseLink, error) {
	settings := settingsOf(details, password)
	if details.Reach == database.Directly {
		client, err := logInToDatabase(ctx, settings, r.network.DialContext)
		return databaseLink{client: client, close: client.Close}, err
	}
	return r.openThroughServer(ctx, details.HostID, settings)
}

func settingsOf(details database.Details, password vault.Secret) mysql.Settings {
	return mysql.Settings{
		Address: details.Address, Port: details.Port, User: details.User, Password: password,
		Database: details.Database, ReadOnly: details.ReadOnly,
		Protection: mysql.Protection(details.Encryption), Certificate: details.Certificate,
	}
}

func (r databaseRoutes) openThroughServer(
	ctx context.Context, server host.ID, settings mysql.Settings,
) (databaseLink, error) {
	tunnel, err := r.tunnels.Open(ctx, server)
	if err != nil {
		return databaseLink{}, err
	}
	settings.Protection = mysql.InsideSSH
	client, err := logInToDatabase(ctx, settings, func(ctx context.Context, _, _ string) (net.Conn, error) {
		return tunnel.DialTCP(ctx, ssh.Endpoint{Address: settings.Address, Port: settings.Port})
	})
	if err != nil {
		tunnel.Close()
		return databaseLink{}, err
	}
	return databaseLink{client: client, ended: tunnel.Ended(), close: func() {
		client.Close()
		tunnel.Close()
	}}, nil
}

func logInToDatabase(ctx context.Context, settings mysql.Settings, dial mysql.DialFunc) (*mysql.Client, error) {
	ctx, cancel := context.WithTimeout(ctx, databaseLoginLimit)
	defer cancel()
	return mysql.Open(ctx, settings, dial)
}

// openDatabases holds at most one link for each saved connection.
type openDatabases struct {
	// ended hears of links that ended on their own.
	ended func(database.ID)

	mutex sync.Mutex
	links map[database.ID]*heldLink
	// opening cancels the links that are being opened.
	opening map[database.ID]*openingLink
	watches sync.WaitGroup
}

// heldLink is a link until released is closed.
type heldLink struct {
	databaseLink
	released chan struct{}
}

type openingLink struct{ cancel context.CancelFunc }

func newOpenDatabases(ended func(database.ID)) *openDatabases {
	return &openDatabases{
		ended: ended, links: map[database.ID]*heldLink{}, opening: map[database.ID]*openingLink{},
	}
}

// connect opens a link in place of the one that id has. Ending id meanwhile cancels it.
func (o *openDatabases) connect(
	ctx context.Context, id database.ID, open func(context.Context) (databaseLink, error),
) (databaseLink, error) {
	o.end(id)
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	attempt := &openingLink{cancel: cancel}
	o.mutex.Lock()
	o.opening[id] = attempt
	o.mutex.Unlock()
	link, err := open(ctx)
	return o.settle(id, attempt, link, err)
}

// settle keeps the link of an attempt, unless it failed or nobody wants it any more.
func (o *openDatabases) settle(
	id database.ID, attempt *openingLink, link databaseLink, err error,
) (databaseLink, error) {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	isWanted := o.opening[id] == attempt
	if isWanted {
		delete(o.opening, id)
	}
	if err != nil {
		return databaseLink{}, err
	}
	if !isWanted {
		link.close()
		return databaseLink{}, &mysql.Failure{Kind: mysql.Stopped}
	}
	o.hold(id, link)
	return link, nil
}

// hold needs the mutex.
func (o *openDatabases) hold(id database.ID, link databaseLink) {
	held := &heldLink{databaseLink: link, released: make(chan struct{})}
	o.links[id] = held
	if link.ended != nil {
		o.watches.Go(func() { o.watch(id, held) })
	}
}

func (o *openDatabases) watch(id database.ID, held *heldLink) {
	select {
	case <-held.released:
	case <-held.ended:
		if o.release(id, held) {
			o.ended(id)
		}
	}
}

// release closes held and tells whether it was the link of id until now.
func (o *openDatabases) release(id database.ID, held *heldLink) bool {
	o.mutex.Lock()
	isHeld := o.links[id] == held
	if isHeld {
		delete(o.links, id)
		close(held.released)
	}
	o.mutex.Unlock()
	if isHeld {
		held.close()
	}
	return isHeld
}

// end closes the link of id, and cancels one that is being opened.
func (o *openDatabases) end(id database.ID) {
	o.mutex.Lock()
	held, attempt := o.links[id], o.opening[id]
	delete(o.opening, id)
	o.mutex.Unlock()
	if attempt != nil {
		attempt.cancel()
	}
	if held != nil {
		o.release(id, held)
	}
}

func (o *openDatabases) endAll() {
	o.mutex.Lock()
	ids := slices.Collect(maps.Keys(o.links))
	ids = slices.AppendSeq(ids, maps.Keys(o.opening))
	o.mutex.Unlock()
	for _, id := range ids {
		o.end(id)
	}
	o.watches.Wait()
}

func (o *openDatabases) client(id database.ID) (databaseClient, error) {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	held := o.links[id]
	if held == nil {
		return nil, &CodedError{Code: codeDatabaseNotConnected, Detail: "expected the ID of an open connection"}
	}
	return held.client, nil
}
