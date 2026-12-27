package sshtest

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"sync"
	"syscall"

	gossh "golang.org/x/crypto/ssh"
)

// LoopbackServer is an in-process SSH server reached through a Unix socket
// pair, so transport tests run the real protocol without a network. Its shell
// echoes what is typed, exits on "exit\n" and hangs up on "drop\n".
//
//	server := sshtest.NewLoopbackServer("s3cret")
//	defer server.Close()
//	dialer := ssh.NewDialer(server, ssh.AcceptAnyHostKey{})
type LoopbackServer struct {
	// PromptOnly makes the server offer keyboard-interactive and no password.
	PromptOnly bool
	// Sizes receives the PTY size at start and after every resize.
	Sizes chan [2]uint32

	password string
	signer   gossh.Signer
	mutex    sync.Mutex
	conns    []net.Conn
	serving  sync.WaitGroup
}

// NewLoopbackServer returns a server that accepts password for any user.
//
//	server := sshtest.NewLoopbackServer("s3cret")
func NewLoopbackServer(password string) *LoopbackServer {
	_, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		panic(fmt.Sprintf("generate ed25519 host key: %v", err))
	}
	signer, err := gossh.NewSignerFromKey(private)
	if err != nil {
		panic(fmt.Sprintf("build host key signer: %v", err))
	}
	return &LoopbackServer{Sizes: make(chan [2]uint32, 16), password: password, signer: signer}
}

// Fingerprint returns the SHA256 fingerprint of the server's host key.
//
//	want := server.Fingerprint()
func (s *LoopbackServer) Fingerprint() string {
	return gossh.FingerprintSHA256(s.signer.PublicKey())
}

// DialContext returns the client end of a new connection to the server. It
// implements ssh.NetworkDialer.
//
//	conn, err := server.DialContext(ctx, "tcp", "test.invalid:22")
func (s *LoopbackServer) DialContext(context.Context, string, string) (net.Conn, error) {
	client, remote, err := socketPair()
	if err != nil {
		return nil, err
	}
	s.mutex.Lock()
	s.conns = append(s.conns, remote)
	s.mutex.Unlock()
	s.serving.Go(func() { s.serve(remote) })
	return client, nil
}

// Close hangs up every connection and waits for its goroutines.
//
//	defer server.Close()
func (s *LoopbackServer) Close() {
	s.mutex.Lock()
	for _, conn := range s.conns {
		_ = conn.Close()
	}
	s.mutex.Unlock()
	s.serving.Wait()
}

func (s *LoopbackServer) serve(conn net.Conn) {
	defer func() { _ = conn.Close() }()
	_, channels, requests, err := gossh.NewServerConn(conn, s.config())
	if err != nil {
		return
	}
	s.serving.Go(func() { gossh.DiscardRequests(requests) })
	for offered := range channels {
		channel, channelRequests, err := offered.Accept()
		if err != nil {
			return
		}
		s.serving.Go(func() { s.answerRequests(channelRequests) })
		s.serving.Go(func() { echoShell(channel, conn) })
	}
}

func (s *LoopbackServer) config() *gossh.ServerConfig {
	config := &gossh.ServerConfig{}
	config.AddHostKey(s.signer)
	if s.PromptOnly {
		config.KeyboardInteractiveCallback = s.checkPrompt
		return config
	}
	config.PasswordCallback = func(_ gossh.ConnMetadata, typed []byte) (*gossh.Permissions, error) {
		return nil, s.checkPassword(string(typed))
	}
	// OpenSSH built without PAM advertises keyboard-interactive and then
	// refuses it without asking anything.
	config.KeyboardInteractiveCallback = func(
		gossh.ConnMetadata, gossh.KeyboardInteractiveChallenge,
	) (*gossh.Permissions, error) {
		return nil, errors.New("no keyboard-interactive devices")
	}
	return config
}

func (s *LoopbackServer) checkPrompt(
	_ gossh.ConnMetadata, challenge gossh.KeyboardInteractiveChallenge,
) (*gossh.Permissions, error) {
	answers, err := challenge("", "", []string{"Password: "}, []bool{false})
	if err != nil {
		return nil, err
	}
	return nil, s.checkPassword(answers[0])
}

func (s *LoopbackServer) checkPassword(typed string) error {
	if typed != s.password {
		return errors.New("wrong password")
	}
	return nil
}

// answerRequests reads the sizes at their offsets in the pty-req (RFC 4254
// section 6.2, after the length-prefixed TERM) and window-change payloads.
func (s *LoopbackServer) answerRequests(requests <-chan *gossh.Request) {
	for request := range requests {
		switch request.Type {
		case "pty-req":
			s.recordSize(request.Payload[4+binary.BigEndian.Uint32(request.Payload):])
		case "window-change":
			s.recordSize(request.Payload)
		}
		if request.WantReply {
			_ = request.Reply(true, nil)
		}
	}
}

func (s *LoopbackServer) recordSize(payload []byte) {
	s.Sizes <- [2]uint32{binary.BigEndian.Uint32(payload), binary.BigEndian.Uint32(payload[4:])}
}

func echoShell(channel gossh.Channel, conn net.Conn) {
	defer func() { _ = channel.Close() }()
	buffer := make([]byte, 1024)
	for {
		count, err := channel.Read(buffer)
		if err != nil {
			return
		}
		switch typed := string(buffer[:count]); typed {
		case "exit\n":
			_, _ = channel.SendRequest("exit-status", false, []byte{0, 0, 0, 3})
			return
		case "drop\n":
			_ = conn.Close()
			return
		default:
			_, _ = io.WriteString(channel, typed)
		}
	}
}

// socketPair stands in for net.Pipe, whose unbuffered writes deadlock while
// both SSH ends send their version banner first.
func socketPair() (client, remote net.Conn, err error) {
	descriptors, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_STREAM|syscall.SOCK_CLOEXEC, 0)
	if err != nil {
		return nil, nil, fmt.Errorf("create socket pair: %w", err)
	}
	if client, err = connFromDescriptor(descriptors[0]); err != nil {
		return nil, nil, err
	}
	if remote, err = connFromDescriptor(descriptors[1]); err != nil {
		return nil, nil, err
	}
	return client, remote, nil
}

func connFromDescriptor(descriptor int) (net.Conn, error) {
	file := os.NewFile(uintptr(descriptor), "socketpair")
	defer func() { _ = file.Close() }()
	conn, err := net.FileConn(file)
	if err != nil {
		return nil, fmt.Errorf("wrap socket %d: %w", descriptor, err)
	}
	return conn, nil
}
