package csms

import (
	"bufio"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/seanlee0923/ocpp/protocol"
)

// handshakeWithProtocolLines sends a WebSocket upgrade request with one
// Sec-WebSocket-Protocol line per element of lines and returns the response.
func handshakeWithProtocolLines(t *testing.T, config Config, lines ...string) *http.Response {
	t.Helper()
	server, err := New(config)
	if err != nil {
		t.Fatal(err)
	}
	httpServer := httptest.NewServer(server)
	t.Cleanup(httpServer.Close)
	conn, err := net.Dial("tcp", strings.TrimPrefix(httpServer.URL, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	request := "GET /CP-001 HTTP/1.1\r\nHost: " + httpServer.Listener.Addr().String() + "\r\n" +
		"Upgrade: websocket\r\nConnection: Upgrade\r\n" +
		"Sec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==\r\nSec-WebSocket-Version: 13\r\n"
	for _, line := range lines {
		request += "Sec-WebSocket-Protocol: " + line + "\r\n"
	}
	if _, err := conn.Write([]byte(request + "\r\n")); err != nil {
		t.Fatal(err)
	}
	response, err := http.ReadResponse(bufio.NewReader(conn), nil)
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
	return response
}

// RFC 6455 §11.3.4: the header may appear more than once, and all its lines
// form one list.
func TestSubprotocolOfferedOnSeveralHeaderLines(t *testing.T) {
	config := Config{Versions: []protocol.Version{protocol.OCPP201}}
	for name, lines := range map[string][]string{
		"one line":  {"ocpp1.6, ocpp2.0.1"},
		"two lines": {"ocpp1.6", "ocpp2.0.1"},
	} {
		t.Run(name, func(t *testing.T) {
			response := handshakeWithProtocolLines(t, config, lines...)
			if response.StatusCode != http.StatusSwitchingProtocols {
				t.Fatalf("status = %d, want 101", response.StatusCode)
			}
			if got := response.Header.Get("Sec-WebSocket-Protocol"); got != "ocpp2.0.1" {
				t.Fatalf("Sec-WebSocket-Protocol = %q, want ocpp2.0.1", got)
			}
		})
	}
}
