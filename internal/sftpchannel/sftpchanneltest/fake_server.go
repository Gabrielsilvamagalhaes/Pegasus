// Package sftpchanneltest holds the fake SFTP server that the tests of files on a server
// share.
package sftpchanneltest

import (
	"encoding/binary"
	"errors"
	"io"
	"io/fs"
	"net"
	"path/filepath"
	"slices"
	"sync"
	"testing"

	"github.com/pkg/sftp"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sftpchannel"
)

// Request is the kind of a request of SFTP version 3.
type Request byte

// The requests that a fake server can be told to hold up or refuse.
const (
	Open     Request = 3
	CloseIt  Request = 4
	Read     Request = 5
	Write    Request = 6
	Lstat    Request = 7
	Fstat    Request = 8
	SetStat  Request = 9
	SetFstat Request = 10
	OpenDir  Request = 11
	ReadDir  Request = 12
	Remove   Request = 13
	Mkdir    Request = 14
	Rmdir    Request = 15
	RealPath Request = 16
	Stat     Request = 17
	Rename   Request = 18
	ReadLink Request = 19
	Extended Request = 200
)

const (
	answerStatus = 101
	answerName   = 104
	answerAttrs  = 105
)

// ofOpenFile are the requests that name an open file and not a path.
var ofOpenFile = []Request{CloseIt, Read, Write, Fstat, SetFstat, ReadDir, Extended}

// FakeSFTPServer answers over a pipe with the files of this computer, so that
// paths of a temporary directory stand for those of a server. It resolves links
// in RealPath, as OpenSSH does and the library behind it does not.
//
//	server := &sftpchanneltest.FakeSFTPServer{}
//	client := server.Connect(t)
type FakeSFTPServer struct {
	// OnRequest sees every request before it is carried out, and an error is the
	// answer in place of that. path is empty for a request about an open file.
	OnRequest func(kind Request, path string) error
	// FollowsNoLink has RealPath answer with the path as it was sent.
	FollowsNoLink bool
	// Attributes, when set, are what every open file is said to have.
	Attributes []byte

	// Near is the end of the client.
	Near    net.Conn
	far     net.Conn
	backend net.Conn
	writing sync.Mutex
	serving sync.WaitGroup
}

// Start serves until the test ends, without a client.
//
//	server.Start(t)
//	client, err := sftpchannel.Start(t.Context(), server.Near)
func (f *FakeSFTPServer) Start(t *testing.T) {
	t.Helper()
	f.Near, f.far = net.Pipe()
	inner, backend := net.Pipe()
	f.backend = backend
	server, err := sftp.NewServer(inner)
	if err != nil {
		t.Fatal(err)
	}
	f.serving.Go(func() { _ = server.Serve(); _ = server.Close() })
	f.serving.Go(func() { f.takeRequests(); _ = f.backend.Close() })
	f.serving.Go(func() { f.returnAnswers(); _ = f.far.Close() })
	t.Cleanup(func() { _ = f.far.Close(); f.serving.Wait() })
}

// Connect serves a client until the test ends.
//
//	client := (&sftpchanneltest.FakeSFTPServer{}).Connect(t)
func (f *FakeSFTPServer) Connect(t *testing.T) *sftpchannel.Client {
	t.Helper()
	f.Start(t)
	client, err := sftpchannel.Start(t.Context(), f.Near)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Close() })
	return client
}

func readPacket(from io.Reader) ([]byte, error) {
	length := make([]byte, 4)
	if _, err := io.ReadFull(from, length); err != nil {
		return nil, err
	}
	body := make([]byte, binary.BigEndian.Uint32(length))
	_, err := io.ReadFull(from, body)
	return body, err
}

func writePacket(to io.Writer, body []byte) error {
	_, err := to.Write(append(binary.BigEndian.AppendUint32(nil, uint32(len(body))), body...))
	return err
}

func (f *FakeSFTPServer) returnAnswers() {
	for {
		body, err := readPacket(f.backend)
		if err != nil || f.answer(body) != nil {
			return
		}
	}
}

func (f *FakeSFTPServer) answer(body []byte) error {
	f.writing.Lock()
	defer f.writing.Unlock()
	return writePacket(f.far, body)
}

func (f *FakeSFTPServer) takeRequests() {
	for {
		body, err := readPacket(f.far)
		if err != nil {
			return
		}
		if own := f.ownAnswer(body); own != nil {
			err = f.answer(own)
		} else {
			err = writePacket(f.backend, body)
		}
		if err != nil {
			return
		}
	}
}

// ownAnswer returns nil for a request that the library is to answer.
func (f *FakeSFTPServer) ownAnswer(body []byte) []byte {
	kind := Request(body[0])
	if len(body) < 9 {
		return nil
	}
	id, text := body[1:5], body[9:9+binary.BigEndian.Uint32(body[5:9])]
	path := string(text)
	if slices.Contains(ofOpenFile, kind) {
		path = ""
	}
	if f.OnRequest != nil {
		if err := f.OnRequest(kind, path); err != nil {
			return refusal(id, err)
		}
	}
	return f.lookAlike(kind, id, path)
}

// lookAlike answers what OpenSSH answers in another way than the library.
func (f *FakeSFTPServer) lookAlike(kind Request, id []byte, path string) []byte {
	switch {
	case kind == Fstat && f.Attributes != nil:
		return append(append([]byte{answerAttrs}, id...), f.Attributes...)
	case kind == RealPath && !f.FollowsNoLink:
		return resolved(id, path)
	default:
		return nil
	}
}

func appendText(to []byte, text string) []byte {
	return append(binary.BigEndian.AppendUint32(to, uint32(len(text))), text...)
}

func refusal(id []byte, reason error) []byte {
	const noSuchFile, permissionDenied, failure = 2, 3, 4
	code := uint32(failure)
	switch {
	case errors.Is(reason, fs.ErrNotExist):
		code = noSuchFile
	case errors.Is(reason, fs.ErrPermission):
		code = permissionDenied
	}
	answer := binary.BigEndian.AppendUint32(append([]byte{answerStatus}, id...), code)
	return appendText(appendText(answer, reason.Error()), "en")
}

func resolved(id []byte, path string) []byte {
	real, err := filepath.EvalSymlinks(path)
	if err == nil {
		real, err = filepath.Abs(real)
	}
	if err != nil {
		return refusal(id, err)
	}
	answer := binary.BigEndian.AppendUint32(append([]byte{answerName}, id...), 1)
	return binary.BigEndian.AppendUint32(appendText(appendText(answer, real), real), 0)
}
