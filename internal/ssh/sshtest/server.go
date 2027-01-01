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

// StallPoint is where a LoopbackServer stops answering, as a stuck server does.
//
//	server.Stall = sshtest.StallShell
type StallPoint string

// The points a server can stall at. The zero value never stalls.
const (
	StallAuthentication StallPoint = "authentication"
	StallChannel        StallPoint = "channel"
	StallShell          StallPoint = "shell"
	// StallExit is a command that does not end before EndCommands. Until then the
	// server confirms no closed channel, as sshd does not (issue #22).
	StallExit StallPoint = "exit"
)

// LoopbackServer is an in-process SSH server reached through a Unix socket
// pair, so transport tests run the real protocol without a network. Its shell
// echoes what is typed, exits on "exit\n" and hangs up on "drop\n". A command
// is printed back as "ran <command>" and exits, unless it is "cut off".
//
//	server := sshtest.NewLoopbackServer("s3cret")
//	defer server.Close()
//	dialer := ssh.NewDialer(server, ssh.AcceptAnyHostKey{})
type LoopbackServer struct {
	// PromptOnly makes the server offer keyboard-interactive and no password.
	PromptOnly bool
	// PromptToo makes the server offer keyboard-interactive beside the password.
	PromptToo bool
	// SecondPrompt, when set, is a hidden question the server asks after it
	// accepted the password, as one asking for a one-time code does.
	SecondPrompt string
	// HangUp makes the server drop the connection when it receives a password.
	HangUp bool
	// Stall is where the server stops answering.
	Stall StallPoint
	// Sizes receives the PTY size at start and after every resize.
	Sizes chan [2]uint32
	// Held hears of every command that StallExit holds.
	Held chan struct{}
	// Signals hears of every signal that a client sent to a command. The channel of the
	// command can close before that, so wait for one here.
	Signals chan string

	password string
	signer   gossh.Signer
	mutex    sync.Mutex
	conns    []net.Conn
	answers  []string
	ended    chan struct{}
	closing  chan struct{}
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
	return &LoopbackServer{
		Sizes: make(chan [2]uint32, 16), Held: make(chan struct{}, 16), Signals: make(chan string, 16), password: password, signer: signer,
		ended: make(chan struct{}), closing: make(chan struct{}),
	}
}

// Fingerprint returns the SHA256 fingerprint of the server's host key.
//
//	want := server.Fingerprint()
func (s *LoopbackServer) Fingerprint() string {
	return gossh.FingerprintSHA256(s.signer.PublicKey())
}

// Answers returns what clients answered to keyboard-interactive prompts.
//
//	if slices.Contains(server.Answers()[1:], "s3cret") { t.Error("password sent twice") }
func (s *LoopbackServer) Answers() []string {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return append([]string(nil), s.answers...)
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
	s.serving.Go(func() { s.serve(&heldConn{Conn: remote, server: s}) })
	return client, nil
}

// Close hangs up every connection and waits for its goroutines.
//
//	defer server.Close()
func (s *LoopbackServer) Close() {
	close(s.closing)
	s.dropConnections()
	s.serving.Wait()
}

func (s *LoopbackServer) dropConnections() {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	for _, conn := range s.conns {
		_ = conn.Close()
	}
}

func (s *LoopbackServer) serve(conn *heldConn) {
	defer func() { _ = conn.Close() }()
	_, channels, requests, err := gossh.NewServerConn(conn, s.config())
	if err != nil {
		return
	}
	s.serving.Go(func() { gossh.DiscardRequests(requests) })
	for offered := range channels {
		if s.Stall == StallChannel {
			continue
		}
		channel, channelRequests, err := offered.Accept()
		if err != nil {
			return
		}
		s.serving.Go(func() { s.answerRequests(channel, conn, channelRequests) })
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
		return s.acceptPassword(string(typed))
	}
	switch {
	case s.PromptToo:
		config.KeyboardInteractiveCallback = s.checkPrompt
	case s.SecondPrompt == "":
		config.KeyboardInteractiveCallback = refuseWithoutPrompt
	}
	return config
}

// refuseWithoutPrompt is what OpenSSH built without PAM does: it advertises
// keyboard-interactive and then refuses it without asking anything.
func refuseWithoutPrompt(gossh.ConnMetadata, gossh.KeyboardInteractiveChallenge) (*gossh.Permissions, error) {
	return nil, errors.New("no keyboard-interactive devices")
}

func (s *LoopbackServer) checkPrompt(
	_ gossh.ConnMetadata, challenge gossh.KeyboardInteractiveChallenge,
) (*gossh.Permissions, error) {
	answer, err := s.ask(challenge, "Password: ")
	if err != nil {
		return nil, err
	}
	if err := s.checkPassword(answer); err != nil || s.SecondPrompt == "" {
		return nil, err
	}
	return s.checkSecondPrompt(nil, challenge)
}

// acceptPassword handles the plain password method.
func (s *LoopbackServer) acceptPassword(typed string) (*gossh.Permissions, error) {
	if s.Stall == StallAuthentication {
		<-s.closing
	}
	if s.HangUp {
		s.dropConnections()
	}
	if err := s.checkPassword(typed); err != nil || s.SecondPrompt == "" {
		return nil, err
	}
	next := gossh.ServerAuthCallbacks{KeyboardInteractiveCallback: s.checkSecondPrompt}
	return nil, &gossh.PartialSuccessError{Next: next}
}

// checkSecondPrompt never lets anyone in: tests only look at what was answered.
func (s *LoopbackServer) checkSecondPrompt(
	_ gossh.ConnMetadata, challenge gossh.KeyboardInteractiveChallenge,
) (*gossh.Permissions, error) {
	if _, err := s.ask(challenge, s.SecondPrompt); err != nil {
		return nil, err
	}
	return nil, errors.New("wrong code")
}

func (s *LoopbackServer) ask(challenge gossh.KeyboardInteractiveChallenge, question string) (string, error) {
	answers, err := challenge("", "", []string{question}, []bool{false})
	if err != nil {
		return "", err
	}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.answers = append(s.answers, answers[0])
	return answers[0], nil
}

func (s *LoopbackServer) checkPassword(typed string) error {
	if typed != s.password {
		return errors.New("wrong password")
	}
	return nil
}

// answerRequests reads the sizes at their offsets in the pty-req (RFC 4254
// section 6.2, after the length-prefixed TERM) and window-change payloads.
//
// The shell echoes only once it was asked for: it closes the channel at the end of
// its input, which comes right behind a command, and that could be before the
// output of the command (issue #22, f82).
func (s *LoopbackServer) answerRequests(channel gossh.Channel, conn *heldConn, requests <-chan *gossh.Request) {
	for request := range requests {
		switch request.Type {
		case "pty-req":
			s.recordSize(request.Payload[4+binary.BigEndian.Uint32(request.Payload):])
		case "window-change":
			s.recordSize(request.Payload)
		case "exec":
			s.holdCommand(conn)
		case "signal":
			s.Signals <- string(request.Payload[4:])
		}
		if request.WantReply && s.Stall != StallShell {
			_ = request.Reply(true, nil)
		}
		if s.Stall != StallShell {
			s.start(channel, conn, request)
		}
	}
}

// start runs what a request asks for, if it asks for something to run.
func (s *LoopbackServer) start(channel gossh.Channel, conn net.Conn, request *gossh.Request) {
	switch {
	case request.Type == "shell":
		s.serving.Go(func() { echoShell(channel, conn) })
	case request.Type == "exec" && s.Stall != StallExit:
		answerExec(channel, string(request.Payload[4:]))
	}
}

// answerExec prints the command back and ends, for "cut off" as when the server
// kills it: without an exit code. "repeat" also prints its input back.
func answerExec(channel gossh.Channel, command string) {
	_, _ = io.WriteString(channel, "ran "+command)
	if command == "repeat" {
		_, _ = io.Copy(channel, channel)
	}
	if command != "cut off" {
		_, _ = channel.SendRequest("exit-status", false, []byte{0, 0, 0, 1})
	}
	_ = channel.Close()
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
