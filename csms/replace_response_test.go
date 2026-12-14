package csms

import (
	"context"
	"errors"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/seanlee0923/ocpp/protocol"
	v16 "github.com/seanlee0923/ocpp/v16"
)

type replaceFixture struct {
	server     *Server
	url        string
	old        *websocket.Conn
	session    *Session
	heartbeats atomic.Int32
	ended      chan error // cause of the old session's OnDisconnect
}

func newReplaceFixture(t *testing.T) *replaceFixture {
	t.Helper()
	f := &replaceFixture{ended: make(chan error, 2)}
	router := NewRouter()
	if err := Handle(router, func(context.Context, *Session, v16.HeartbeatRequest) (v16.HeartbeatConfirmation, error) {
		f.heartbeats.Add(1)
		return v16.HeartbeatConfirmation{CurrentTime: "2026-01-01T00:00:00Z"}, nil
	}); err != nil {
		t.Fatal(err)
	}
	connected := make(chan *Session, 2)
	server, err := New(Config{
		Router: router, Versions: []protocol.Version{protocol.OCPP16},
		OnDuplicateSession: func(context.Context, DuplicateSessionAttempt) (DuplicateSessionDecision, error) {
			return ReplaceExistingSession, nil
		},
		OnConnect:    func(session *Session) { connected <- session },
		OnDisconnect: func(_ *Session, cause error) { f.ended <- cause },
	})
	if err != nil {
		t.Fatal(err)
	}
	httpServer := httptest.NewServer(server)
	t.Cleanup(httpServer.Close)
	f.server, f.url = server, httpServer.URL
	f.old = dialStationIdentity(t, f.url, protocol.OCPP16, "CP-001")
	t.Cleanup(func() { _ = f.old.Close() })
	f.session = <-connected
	return f
}

// call starts a Reset on the old session and returns once the station has it.
func (f *replaceFixture) call(t *testing.T) (id string, result chan error) {
	t.Helper()
	result = make(chan error, 1)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_, err := Call[v16.ResetRequest, v16.ResetConfirmation](ctx, f.session, v16.ResetRequest{Type: v16.ResetRequestTypeSoft})
		result <- err
	}()
	_ = f.old.SetReadDeadline(time.Now().Add(2 * time.Second))
	_, data, err := f.old.ReadMessage()
	if err != nil {
		t.Fatal(err)
	}
	message, err := protocol.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	return message.UniqueID(), result
}

func (f *replaceFixture) replace(t *testing.T) {
	t.Helper()
	conn := dialStationIdentity(t, f.url, protocol.OCPP16, "CP-001")
	t.Cleanup(func() { _ = conn.Close() })
	for deadline := time.Now().Add(2 * time.Second); ; time.Sleep(time.Millisecond) {
		if session, ok := f.server.Session("CP-001"); ok && session != f.session {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("session was not replaced")
		}
	}
	// Give a server that closes the old connection at once time to do it.
	time.Sleep(50 * time.Millisecond)
}

func (f *replaceFixture) assertEndedReplaced(t *testing.T) {
	t.Helper()
	select {
	case cause := <-f.ended:
		if !errors.Is(cause, ErrSessionReplaced) {
			t.Errorf("OnDisconnect cause = %v, want ErrSessionReplaced", cause)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("the replaced session did not end")
	}
}

// A response already on its way when the Charging Station reconnects still
// completes the Call.
func TestReplacedSessionDeliversResponseInFlight(t *testing.T) {
	for _, closes := range []bool{false, true} {
		f := newReplaceFixture(t)
		id, result := f.call(t)
		f.replace(t)
		if err := f.old.WriteMessage(websocket.TextMessage, []byte(`[3,"`+id+`",{"status":"Accepted"}]`)); err != nil {
			t.Fatalf("old connection was closed before the response: %v", err)
		}
		if closes {
			_ = f.old.Close()
		}
		select {
		case err := <-result:
			if err != nil {
				t.Fatalf("Call = %v", err)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("Call did not return")
		}
		f.assertEndedReplaced(t)
	}
}

// A Charging Station that never answers only delays the failure briefly, and
// the old connection takes no new work meanwhile.
func TestReplacedSessionWithoutResponseStillEnds(t *testing.T) {
	f := newReplaceFixture(t)
	_, result := f.call(t)
	started := time.Now()
	f.replace(t)

	_ = f.old.WriteMessage(websocket.TextMessage, []byte(`[2,"late","Heartbeat",{}]`))
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := Call[v16.ResetRequest, v16.ResetConfirmation](ctx, f.session, v16.ResetRequest{Type: v16.ResetRequestTypeSoft}); !errors.Is(err, ErrSessionReplaced) {
		t.Errorf("new Call on the replaced session = %v, want ErrSessionReplaced", err)
	}

	select {
	case err := <-result:
		if !errors.Is(err, ErrSessionReplaced) {
			t.Errorf("Call = %v, want ErrSessionReplaced", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Call did not return")
	}
	if waited := time.Since(started); waited > 4*time.Second {
		t.Errorf("failing the Call took %v", waited)
	}
	f.assertEndedReplaced(t)
	if count := f.heartbeats.Load(); count != 0 {
		t.Errorf("the replaced connection had %d CALLs handled", count)
	}
}
