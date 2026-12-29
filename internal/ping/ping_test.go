package ping_test

import (
	"net"
	"testing"
	"time"

	"github.com/dotsem/tuSSHi/internal/ping"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// listen opens a TCP port on host and returns the port.
func listen(t *testing.T, host string) (string, net.Listener) {
	t.Helper()
	listener, err := net.Listen("tcp", net.JoinHostPort(host, "0"))
	if err != nil && host == "::1" {
		t.Skipf("no IPv6 loopback: %v", err)
	}
	require.NoError(t, err)
	t.Cleanup(func() { _ = listener.Close() })
	_, port, err := net.SplitHostPort(listener.Addr().String())
	require.NoError(t, err)
	return port, listener
}

func TestPing(t *testing.T) {
	tests := []struct{ name, listenOn, target string }{
		{"ipv4", "127.0.0.1", "127.0.0.1"},
		{"bare ipv6", "::1", "::1"},
		{"bracketed ipv6", "::1", "[::1]"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			port, _ := listen(t, tt.listenOn)
			assert.True(t, ping.Ping(tt.target, port, time.Second).Online)
		})
	}

	t.Run("closed port is offline", func(t *testing.T) {
		port, listener := listen(t, "127.0.0.1")
		require.NoError(t, listener.Close())
		assert.Equal(t, ping.Result{}, ping.Ping("127.0.0.1", port, time.Second))
	})
}
