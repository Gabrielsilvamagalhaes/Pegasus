package transfer_test

import (
	"encoding/binary"
	"errors"
	"io"
	"io/fs"
	"net"
	"path/filepath"
	"sync"
	"testing"

	"github.com/pkg/sftp"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/transfer"
)

// The requests and answers of SFTP version 3 that the fake server looks at.
const (
	sftpOpen     = 3
	sftpClose    = 4
	sftpWrite    = 6
	sftpLstat    = 7
	sftpFstat    = 8
	sftpRemove   = 13
	sftpRmdir    = 15
	sftpRealPath = 16
	sftpExtended = 200

	sftpStatus = 101
	sftpName   = 104
	sftpAttrs  = 105
)

// FakeSFTPServer answers over a pipe with the files of this computer, so that
// paths of a temporary directory stand for those of a server. It resolves links
// in RealPath, as OpenSSH does and the library behind it does not.
type FakeSFTPServer struct {
	// OnRequest sees every request before it is carried out, and an error is the
	// answer in place of that. path is empty for a request about an open file.
	OnRequest func(kind byte, path string) error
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

func (f *FakeSFTPServer) start(t *testing.T) {
	t.Helper()
	f.Near, f.far = net.Pipe()
	inner, backend := net.Pipe()
	f.backend = backend
	server, err := sftp.NewServer(inner)
	must(t, err)
	f.serving.Go(func() { _ = server.Serve(); _ = server.Close() })
	f.serving.Go(func() { f.takeRequests(); _ = f.backend.Close() })
	f.serving.Go(func() { f.returnAnswers(); _ = f.far.Close() })
	t.Cleanup(func() { _ = f.far.Close(); f.serving.Wait() })
}

func (f *FakeSFTPServer) connect(t *testing.T) *transfer.SFTP {
	t.Helper()
	f.start(t)
	remote, err := transfer.NewSFTP(t.Context(), f.Near)
	must(t, err)
	t.Cleanup(func() { _ = remote.Close() })
	return remote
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
	kind := body[0]
	if len(body) < 9 {
		return nil
	}
	id, text := body[1:5], body[9:9+binary.BigEndian.Uint32(body[5:9])]
	path := string(text)
	if kind == sftpClose || kind == sftpWrite || kind == sftpFstat || kind == sftpExtended {
		path = ""
	}
	if f.OnRequest != nil {
		if err := f.OnRequest(kind, path); err != nil {
			return refusal(id, err)
		}
	}
	switch {
	case kind == sftpFstat && f.Attributes != nil:
		return append(append([]byte{sftpAttrs}, id...), f.Attributes...)
	case kind == sftpRealPath && !f.FollowsNoLink:
		return resolved(id, path)
	default:
		return nil
	}
}

func appendText(to []byte, text string) []byte {
	return append(binary.BigEndian.AppendUint32(to, uint32(len(text))), text...)
}

func refusal(id []byte, reason error) []byte {
	const noSuchFile, failure = 2, 4
	code := uint32(failure)
	if errors.Is(reason, fs.ErrNotExist) {
		code = noSuchFile
	}
	answer := binary.BigEndian.AppendUint32(append([]byte{sftpStatus}, id...), code)
	return appendText(appendText(answer, reason.Error()), "en")
}

func resolved(id []byte, path string) []byte {
	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		return refusal(id, err)
	}
	answer := binary.BigEndian.AppendUint32(append([]byte{sftpName}, id...), 1)
	return binary.BigEndian.AppendUint32(appendText(appendText(answer, real), real), 0)
}

func serveSFTP(t *testing.T) *transfer.SFTP {
	t.Helper()
	return (&FakeSFTPServer{}).connect(t)
}
