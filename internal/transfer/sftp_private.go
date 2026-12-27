package transfer

import (
	"encoding/binary"
	"io"
)

// What an SSH_FXP_OPEN request is made of (draft-ietf-secsh-filexfer-02,
// sections 3, 5 and 6.3).
const (
	fxpLengthBytes    = 4
	fxpOpen           = 3
	fxfCreate         = 0x08
	fxAttrPermissions = 0x04
	// openTrailerBytes are the open flags and the attribute flags at the end of
	// a request without attributes.
	openTrailerBytes = 8
	partMode         = 0o600
)

// privateCreator makes every file the SFTP client creates private from its first
// instant. The client library sends no mode when it opens a file, so the server
// would create it readable by others, and one of them could keep it open while
// the content arrives (issue #24).
type privateCreator struct {
	io.WriteCloser
	// left is how much of the current packet is still to come.
	left int
}

// Write implements io.Writer. The library writes the head of a packet in one
// call, and a request to open a file whole.
func (p *privateCreator) Write(data []byte) (int, error) {
	if p.left > 0 || len(data) <= fxpLengthBytes {
		p.left = max(p.left-len(data), 0)
		return p.WriteCloser.Write(data)
	}
	p.left = fxpLengthBytes + int(binary.BigEndian.Uint32(data)) - len(data)
	if !isBareCreation(data) || p.left != 0 {
		return p.WriteCloser.Write(data)
	}
	if _, err := p.WriteCloser.Write(withPartMode(data)); err != nil {
		return 0, err
	}
	return len(data), nil
}

// isBareCreation tells whether packet creates a file without saying its mode.
func isBareCreation(packet []byte) bool {
	if packet[fxpLengthBytes] != fxpOpen || len(packet) < fxpLengthBytes+1+openTrailerBytes {
		return false
	}
	trailer := packet[len(packet)-openTrailerBytes:]
	return binary.BigEndian.Uint32(trailer)&fxfCreate != 0 && binary.BigEndian.Uint32(trailer[4:]) == 0
}

func withPartMode(packet []byte) []byte {
	private := append([]byte{}, packet[:len(packet)-4]...)
	private = binary.BigEndian.AppendUint32(private, fxAttrPermissions)
	private = binary.BigEndian.AppendUint32(private, partMode)
	binary.BigEndian.PutUint32(private, uint32(len(private)-fxpLengthBytes))
	return private
}
