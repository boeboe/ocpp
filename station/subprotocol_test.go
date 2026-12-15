package station_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/seanlee0923/ocpp/protocol"
	"github.com/seanlee0923/ocpp/station"
)

// RFC 6455 §4.1: a client fails the connection when the server selects a
// subprotocol the client did not offer.
func TestStationRejectsSubprotocolItDidNotOffer(t *testing.T) {
	for answer, wantConnected := range map[protocol.Version]bool{
		protocol.OCPP16:  true,
		protocol.OCPP201: false,
	} {
		t.Run(string(answer), func(t *testing.T) {
			upgrader := websocket.Upgrader{}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				conn, err := upgrader.Upgrade(w, r, http.Header{"Sec-Websocket-Protocol": {string(answer)}})
				if err != nil {
					return
				}
				defer func() { _ = conn.Close() }()
				_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
				_, _, _ = conn.ReadMessage()
			}))
			defer server.Close()

			connected := make(chan struct{}, 1)
			st, err := station.New(station.Config{
				URL: wsURL(server.URL), Identity: "CP-001", Version: protocol.OCPP16,
				OnConnect: func(*station.Station) { connected <- struct{}{} },
			})
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			result := make(chan error, 1)
			go func() { result <- st.Run(ctx) }()

			if wantConnected {
				select {
				case <-connected:
				case err := <-result:
					t.Fatalf("Run returned %v without connecting", err)
				case <-ctx.Done():
					t.Fatal("did not connect")
				}
				st.Stop()
				<-result
				return
			}
			select {
			case <-connected:
				st.Stop()
				<-result
				t.Fatalf("connected although the CSMS selected %s", answer)
			case err := <-result:
				if err == nil {
					t.Fatal("Run returned nil")
				}
			case <-ctx.Done():
				t.Fatal("Run did not return")
			}
		})
	}
}
