package transfer_test

import (
	"bytes"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/transfer"
)

// FakeStream keeps what is written to it.
type FakeStream struct{ bytes.Buffer }

// Close implements io.Closer.
func (*FakeStream) Close() error { return nil }

func TestOnlyTheCreationOfAFileIsGivenAMode(t *testing.T) {
	creation := "\x00\x00\x00\x12\x03\x00\x00\x00\x01\x00\x00\x00\x01a\x00\x00\x00\x2a\x00\x00\x00\x00"
	private := "\x00\x00\x00\x16\x03\x00\x00\x00\x01\x00\x00\x00\x01a\x00\x00\x00\x2a\x00\x00\x00\x04\x00\x00\x01\x80"
	reading := "\x00\x00\x00\x12\x03\x00\x00\x00\x01\x00\x00\x00\x01a\x00\x00\x00\x01\x00\x00\x00\x00"
	head := "\x00\x00\x00\x20\x06\x00\x00\x00\x02\x00\x00\x00\x01h"
	cases := map[string]struct {
		written []string
		want    string
	}{
		"a creation":                       {[]string{creation}, private},
		"two creations":                    {[]string{creation, creation}, private + private},
		"a file opened for reading":        {[]string{reading}, reading},
		"content that looks like creation": {[]string{head, creation}, head + creation},
		"a creation after content":         {[]string{head, creation, creation}, head + creation + private},
	}
	for name, tc := range cases {
		stream := &FakeStream{}
		creator := transfer.PrivateCreator(stream)
		for _, packet := range tc.written {
			if count, err := creator.Write([]byte(packet)); count != len(packet) || err != nil {
				t.Errorf("%s: Write() = %d, %v; want %d", name, count, err, len(packet))
			}
		}
		if stream.String() != tc.want {
			t.Errorf("%s: sent %q, want %q", name, stream, tc.want)
		}
	}
}
