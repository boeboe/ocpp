package csms

import (
	"bufio"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// RFC 6455 §4.2.1: the opening handshake is an HTTP/1.1 or higher GET.
func TestUpgradeRequiresHTTP11(t *testing.T) {
	for proto, want := range map[string]int{
		"HTTP/1.1": http.StatusSwitchingProtocols,
		"HTTP/1.0": http.StatusBadRequest,
	} {
		t.Run(proto, func(t *testing.T) {
			server, err := New(Config{})
			if err != nil {
				t.Fatal(err)
			}
			httpServer := httptest.NewServer(server)
			defer httpServer.Close()
			conn, err := net.Dial("tcp", strings.TrimPrefix(httpServer.URL, "http://"))
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = conn.Close() }()
			request := "GET /CP-001 " + proto + "\r\nHost: " + httpServer.Listener.Addr().String() + "\r\n" +
				"Upgrade: websocket\r\nConnection: Upgrade\r\n" +
				"Sec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==\r\nSec-WebSocket-Version: 13\r\n" +
				"Sec-WebSocket-Protocol: ocpp1.6\r\n\r\n"
			if _, err := conn.Write([]byte(request)); err != nil {
				t.Fatal(err)
			}
			response, err := http.ReadResponse(bufio.NewReader(conn), nil)
			if err != nil {
				t.Fatal(err)
			}
			_ = response.Body.Close()
			if response.StatusCode != want {
				t.Fatalf("status = %d, want %d", response.StatusCode, want)
			}
		})
	}
}
