package ssh

import (
	"context"
	"errors"
	"strings"
	"testing"

	"golang.org/x/crypto/ssh"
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

func TestAServerThatForbidsTunnelsIsToldFromAPortWithoutAnswer(t *testing.T) {
	for reason, want := range map[ssh.RejectionReason]bool{ssh.Prohibited: true, ssh.ConnectionFailed: false} {
		err := tunnelError(&ssh.OpenChannelError{Reason: reason, Message: "no"})
		if errors.Is(err, ErrTunnelForbidden) != want {
			t.Errorf("tunnelError(%v) = %v, want forbidden: %v", reason, err, want)
		}
	}
}
