package csms

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/seanlee0923/ocpp/protocol"
)

// The old connection drops while its replacement is still being set up, and
// the replacement then fails. Nothing must be left behind.
func TestSessionEndingDuringFailedReplacementIsRemoved(t *testing.T) {
	disconnected := make(chan struct{})
	var dropOld func()
	server, err := New(Config{
		Router:   NewRouter(),
		Versions: []protocol.Version{protocol.OCPP16},
		OnDuplicateSession: func(context.Context, DuplicateSessionAttempt) (DuplicateSessionDecision, error) {
			return ReplaceExistingSession, nil
		},
		OnDisconnect: func(*Session, error) { close(disconnected) },
		Security: SecurityConfig{OnEvent: func(_ context.Context, event SecurityEvent) {
			if event.Type != SecurityEventSessionReplaced {
				return
			}
			dropOld()
			select {
			case <-disconnected:
			case <-time.After(2 * time.Second):
				t.Error("old session did not end")
			}
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	httpServer := httptest.NewServer(server)
	defer httpServer.Close()

	old := dialStationIdentity(t, httpServer.URL, protocol.OCPP16, "CP-001")
	dropOld = func() { _ = old.Close() }
	waitSessionCount(t, server, 1)

	// Passes every check up to the WebSocket upgrade, which then fails for lack
	// of a Sec-WebSocket-Key.
	request, err := http.NewRequest(http.MethodGet, httpServer.URL+"/CP-001", nil)
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Connection", "Upgrade")
	request.Header.Set("Upgrade", "websocket")
	request.Header.Set("Sec-WebSocket-Version", "13")
	request.Header.Set("Sec-WebSocket-Protocol", string(protocol.OCPP16))
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
	select {
	case <-disconnected:
	default:
		t.Fatalf("the replacement was never approved: %s", response.Status)
	}

	waitSessionCount(t, server, 0)
	if _, ok := server.Session("CP-001"); ok {
		t.Error("the ended session is still registered")
	}
}

func waitSessionCount(t *testing.T, server *Server, want int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for server.SessionCount() != want || len(server.Sessions()) != want {
		if time.Now().After(deadline) {
			t.Fatalf("SessionCount = %d, len(Sessions) = %d, want %d", server.SessionCount(), len(server.Sessions()), want)
		}
		time.Sleep(time.Millisecond)
	}
}
