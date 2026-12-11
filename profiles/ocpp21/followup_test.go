package ocpp21

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/seanlee0923/ocpp/csms"
	"github.com/seanlee0923/ocpp/protocol"
	"github.com/seanlee0923/ocpp/v21"
)

// While Pending, what a station sends because the CSMS asked is accepted, and
// only if the station accepted the request.
func TestRequestsAdmitTheirFollowUpWhilePending(t *testing.T) {
	router := csms.NewRouter()
	profile, err := NewProfile(router)
	if err != nil {
		t.Fatal(err)
	}
	if err := profile.HandleBootNotification(func(context.Context, *csms.Session, v21.BootNotificationRequest) (v21.BootNotificationConfirmation, error) {
		return v21.BootNotificationConfirmation{CurrentTime: "2026-01-01T00:00:00Z", Interval: 300, Status: v21.BootNotificationConfirmationRegistrationStatusEnumPending}, nil
	}); err != nil {
		t.Fatal(err)
	}
	connected := make(chan *csms.Session, 1)
	server, err := csms.New(csms.Config{Router: router, OnConnect: func(session *csms.Session) { connected <- session }})
	if err != nil {
		t.Fatal(err)
	}
	httpServer := httptest.NewServer(server)
	defer httpServer.Close()
	dialer := websocket.Dialer{Subprotocols: []string{string(protocol.OCPP21)}}
	conn, _, err := dialer.Dial("ws"+strings.TrimPrefix(httpServer.URL, "http")+"/CP-001", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	session := <-connected
	read := func() protocol.Message {
		_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
		_, data, err := conn.ReadMessage()
		if err != nil {
			t.Fatal(err)
		}
		message, err := protocol.Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		return message
	}
	if err := conn.WriteMessage(websocket.TextMessage, []byte(`[2,"boot","BootNotification",{"reason":"PowerUp","chargingStation":{"model":"m","vendorName":"v"}}]`)); err != nil {
		t.Fatal(err)
	}
	if response := read(); response.Type() != protocol.CallResultType {
		t.Fatalf("boot = %#v", response)
	}

	for _, test := range []struct {
		action, followUp  string
		accepted, refused string // confirmations; refused is empty if there is no way to refuse
		call              func(context.Context) error
	}{
		{"GetLog", "LogStatusNotification", `{"status":"Accepted"}`, `{"status":"Rejected"}`, func(ctx context.Context) error {
			var request v21.GetLogRequest
			if err := json.Unmarshal([]byte(`{"logType":"DiagnosticsLog","requestId":1,"log":{"remoteLocation":"ftp://x"}}`), &request); err != nil {
				return err
			}
			_, err := profile.CallGetLog(ctx, session, request)
			return err
		}},
		{"UpdateFirmware", "FirmwareStatusNotification", `{"status":"AcceptedCanceled"}`, `{"status":"Rejected"}`, func(ctx context.Context) error {
			var request v21.UpdateFirmwareRequest
			if err := json.Unmarshal([]byte(`{"requestId":1,"firmware":{"location":"ftp://x","retrieveDateTime":"2026-01-01T00:00:00Z"}}`), &request); err != nil {
				return err
			}
			_, err := profile.CallUpdateFirmware(ctx, session, request)
			return err
		}},
		{"PublishFirmware", "PublishFirmwareStatusNotification", `{"status":"Accepted"}`, `{"status":"Rejected"}`, func(ctx context.Context) error {
			var request v21.PublishFirmwareRequest
			if err := json.Unmarshal([]byte(`{"location":"ftp://x","checksum":"0123456789abcdef0123456789abcdef","requestId":1}`), &request); err != nil {
				return err
			}
			_, err := profile.CallPublishFirmware(ctx, session, request)
			return err
		}},
		{"GetChargingProfiles", "ReportChargingProfiles", `{"status":"Accepted"}`, `{"status":"NoProfiles"}`, func(ctx context.Context) error {
			var request v21.GetChargingProfilesRequest
			if err := json.Unmarshal([]byte(`{"requestId":1,"chargingProfile":{"chargingProfilePurpose":"TxDefaultProfile"}}`), &request); err != nil {
				return err
			}
			_, err := profile.CallGetChargingProfiles(ctx, session, request)
			return err
		}},
		{"GetDERControl", "ReportDERControl", `{"status":"Accepted"}`, `{"status":"NotFound"}`, func(ctx context.Context) error {
			var request v21.GetDERControlRequest
			if err := json.Unmarshal([]byte(`{"requestId":1}`), &request); err != nil {
				return err
			}
			_, err := profile.CallGetDERControl(ctx, session, request)
			return err
		}},
	} {
		answer := func(confirmation string) {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			done := make(chan error, 1)
			go func() { done <- test.call(ctx) }()
			call := read().(protocol.Call)
			if err := conn.WriteMessage(websocket.TextMessage, []byte(`[3,"`+call.ID+`",`+confirmation+`]`)); err != nil {
				t.Fatal(err)
			}
			if err := <-done; err != nil {
				t.Fatalf("%s: %v", test.action, err)
			}
		}
		if test.refused != "" {
			answer(test.refused)
			if profile.wasRequested(session, test.followUp) {
				t.Errorf("%s was refused, but %s is accepted", test.action, test.followUp)
			}
		}
		answer(test.accepted)
		if !profile.wasRequested(session, test.followUp) {
			t.Errorf("%s was accepted, but %s is still refused", test.action, test.followUp)
		}
	}
}
