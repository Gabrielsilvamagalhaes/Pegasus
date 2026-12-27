package ssh

import (
	"context"
	"strings"
	"testing"
)

func TestDialTCPRejectsAPortOutOfRange(t *testing.T) {
	var connection clientConnection
	for _, port := range []int{0, 65536} {
		_, err := connection.DialTCP(context.Background(), Endpoint{Address: "localhost", Port: port})
		if err == nil || !strings.Contains(err.Error(), "expected 1-65535") {
			t.Errorf("DialTCP(port %d) error = %v, want the expected range", port, err)
		}
	}
}
