package transfer_test

import (
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sftpchannel/sftpchanneltest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/transfer"
)

func connect(t *testing.T, server *sftpchanneltest.FakeSFTPServer) *transfer.SFTP {
	t.Helper()
	remote := transfer.NewSFTP(t.Context(), server.Connect(t))
	t.Cleanup(func() { _ = remote.Close() })
	return remote
}

func serveSFTP(t *testing.T) *transfer.SFTP {
	t.Helper()
	return connect(t, &sftpchanneltest.FakeSFTPServer{})
}
