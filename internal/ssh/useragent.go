package ssh

import (
	"context"
	"errors"
	"fmt"
	"net"
	"slices"
	"time"

	gossh "golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"
)

// listTimeout is far above what a list takes, which asks the user nothing.
const listTimeout = 10 * time.Second

// Reasons ssh-agent is of no use, for errors.Is.
var (
	// ErrNoUserAgent means no ssh-agent answers.
	ErrNoUserAgent = errors.New("no ssh-agent answers: expected SSH_AUTH_SOCK to name its socket")
	// ErrNoHeldKey means ssh-agent does not hold the wanted key, or any key.
	ErrNoHeldKey = errors.New("ssh-agent does not hold the key: expected one added with ssh-add")
)

// HeldKey is what ssh-agent says of a key it holds. All of it is public.
//
//	HeldKey{Fingerprint: "SHA256:…", Algorithm: "ssh-ed25519", Name: "ana@laptop"}
type HeldKey struct {
	Fingerprint string `json:"fingerprint"`
	// Algorithm is as SSH names it. One of a security key starts with "sk-".
	Algorithm string `json:"algorithm"`
	// Bits is the size of an RSA key, and 0 for the others.
	Bits int `json:"bits"`
	// Name is the comment of the key, which may be empty.
	Name string `json:"name"`
}

// SigningWatcher hears of signatures, because ssh-agent may ask the user first: to
// touch a security key, or to accept in the window of a password manager.
//
//	settled := watcher.SigningStarted(cancel)
type SigningWatcher interface {
	// SigningStarted is called before ssh-agent is asked. cancel gives up on the
	// signature. The function it returns is called once, when there is an answer.
	SigningStarted(cancel func()) (settled func())
}

// UserAgent is the ssh-agent of the user. The private keys stay in it. It is asked
// anew for each list and each signature, so a restarted one is found again.
//
//	held := ssh.NewUserAgent(&net.Dialer{}, os.Getenv("SSH_AUTH_SOCK"), watcher)
type UserAgent struct {
	network NetworkDialer
	socket  string
	watcher SigningWatcher
}

// NewUserAgent returns the ssh-agent that listens on socket. An empty one is no agent.
//
//	held := ssh.NewUserAgent(&net.Dialer{}, os.Getenv("SSH_AUTH_SOCK"), watcher)
func NewUserAgent(network NetworkDialer, socket string, watcher SigningWatcher) *UserAgent {
	return &UserAgent{network: network, socket: socket, watcher: watcher}
}

// Keys lists what ssh-agent holds, in its order. It fails with ErrNoUserAgent.
//
//	keys, err := held.Keys(ctx)
func (u *UserAgent) Keys(ctx context.Context) ([]HeldKey, error) {
	listed, err := u.list(ctx)
	if err != nil {
		return nil, err
	}
	keys := make([]HeldKey, 0, len(listed))
	for _, key := range listed {
		public, err := gossh.ParsePublicKey(key.Marshal())
		if err != nil {
			continue // a kind of key that x/crypto cannot offer either
		}
		keys = append(keys, HeldKey{
			Fingerprint: gossh.FingerprintSHA256(public), Algorithm: public.Type(), Bits: rsaBits(public), Name: key.Comment,
		})
	}
	return keys, nil
}

// Credential offers the key with that fingerprint, or all of them for an empty one.
// ctx also ends a signature that ssh-agent still owes. It fails with ErrNoUserAgent
// and ErrNoHeldKey, before anything is sent to a server.
//
//	credential, err := held.Credential(ctx, "SHA256:…")
func (u *UserAgent) Credential(ctx context.Context, fingerprint string) (HeldKeys, error) {
	listed, err := u.list(ctx)
	if err != nil {
		return HeldKeys{}, err
	}
	var offered []gossh.PublicKey
	for _, key := range listed {
		public, err := gossh.ParsePublicKey(key.Marshal())
		if err == nil && (fingerprint == "" || gossh.FingerprintSHA256(public) == fingerprint) {
			offered = append(offered, public)
		}
	}
	if len(offered) == 0 {
		return HeldKeys{}, fmt.Errorf("%w: %q", ErrNoHeldKey, fingerprint)
	}
	return HeldKeys{agent: u, ctx: ctx, keys: offered}, nil
}

func (u *UserAgent) list(ctx context.Context) ([]*agent.Key, error) {
	ctx, cancel := context.WithTimeout(ctx, listTimeout)
	defer cancel()
	var listed []*agent.Key
	err := u.ask(ctx, func(asked agent.ExtendedAgent) (err error) {
		listed, err = asked.List()
		return err
	})
	if err != nil && !errors.Is(err, ErrNoUserAgent) {
		err = fmt.Errorf("%w: %w", ErrNoUserAgent, err)
	}
	return listed, err
}

// ask makes one request on a connection of its own, which ctx closes.
func (u *UserAgent) ask(ctx context.Context, request func(agent.ExtendedAgent) error) error {
	if u.socket == "" {
		return ErrNoUserAgent
	}
	conn, err := u.network.DialContext(ctx, "unix", u.socket)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrNoUserAgent, err)
	}
	defer closeQuietly(conn)
	defer context.AfterFunc(ctx, func() { closeQuietly(conn) })()
	if err := request(agent.NewClient(conn)); err != nil {
		return errors.Join(ctx.Err(), err)
	}
	return nil
}

func closeQuietly(conn net.Conn) { _ = conn.Close() }

func rsaBits(key gossh.PublicKey) int {
	if key.Type() != gossh.KeyAlgoRSA {
		return 0
	}
	var fields struct {
		Name string
		E, N []byte
	}
	if gossh.Unmarshal(key.Marshal(), &fields) != nil {
		return 0
	}
	modulus := slices.Clone(fields.N)
	for len(modulus) > 0 && modulus[0] == 0 {
		modulus = modulus[1:]
	}
	return len(modulus) * 8
}
