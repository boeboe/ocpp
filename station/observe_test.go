package station_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/seanlee0923/ocpp/csms"
	"github.com/seanlee0923/ocpp/protocol"
	"github.com/seanlee0923/ocpp/station"
	v16 "github.com/seanlee0923/ocpp/v16"
)

// observer is both a Logger and a Metrics, for either side of a connection.
type observer struct {
	mu      sync.Mutex
	logs    []protocol.LogRecord
	metrics []protocol.MetricEvent
}

func (o *observer) Log(_ context.Context, record protocol.LogRecord) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.logs = append(o.logs, record)
}

func (o *observer) Record(_ context.Context, event protocol.MetricEvent) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.metrics = append(o.metrics, event)
}

// logLines and metricLines summarize what was reported.
func (o *observer) logLines() []string {
	o.mu.Lock()
	defer o.mu.Unlock()
	var lines []string
	for _, record := range o.logs {
		line := string(record.Event)
		for _, part := range []string{record.Action, string(record.ErrorCode), record.Reason} {
			if part != "" {
				line += " " + part
			}
		}
		lines = append(lines, line)
	}
	return lines
}

func (o *observer) metricLines() []string {
	o.mu.Lock()
	defer o.mu.Unlock()
	var lines []string
	for _, event := range o.metrics {
		line := event.Type.String()
		for _, part := range []string{event.Action, string(event.ErrorCode)} {
			if part != "" {
				line += " " + part
			}
		}
		lines = append(lines, line)
	}
	return lines
}

func assertLines(t *testing.T, label string, got, want []string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("%s:\n got: %q\nwant: %q", label, got, want)
	}
}

func TestStationReportsToLoggerAndMetrics(t *testing.T) {
	router := csms.NewRouter()
	if err := csms.Handle(router, func(context.Context, *csms.Session, v16.HeartbeatRequest) (v16.HeartbeatConfirmation, error) {
		return v16.HeartbeatConfirmation{CurrentTime: time.Now().UTC().Format(time.RFC3339)}, nil
	}); err != nil {
		t.Fatal(err)
	}
	connected := make(chan *csms.Session, 1)
	serverSide := &observer{}
	server, err := csms.New(csms.Config{
		Router: router, Versions: []protocol.Version{protocol.OCPP16},
		// The same type serves both sides.
		Logger:    serverSide,
		OnConnect: func(session *csms.Session) { connected <- session },
	})
	if err != nil {
		t.Fatal(err)
	}
	httpServer := httptest.NewServer(server)
	defer httpServer.Close()

	seen := &observer{}
	disconnected := make(chan struct{})
	st, err := station.New(station.Config{
		URL: wsURL(httpServer.URL), Identity: "CP-001", Version: protocol.OCPP16,
		Logger: seen, Metrics: seen,
		// Keeps the order of what is reported deterministic.
		MaxConcurrentHandlers: 1,
		OnDisconnect:          func(*station.Station, error) { close(disconnected) },
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := station.Handle(st, func(context.Context, v16.ResetRequest) (v16.ResetConfirmation, error) {
		return v16.ResetConfirmation{Status: v16.ResetConfirmationStatusAccepted}, nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := station.Handle(st, func(context.Context, v16.UnlockConnectorRequest) (v16.UnlockConnectorConfirmation, error) {
		return v16.UnlockConnectorConfirmation{}, errors.New("jammed: secret detail")
	}); err != nil {
		t.Fatal(err)
	}
	result := make(chan error, 1)
	go func() { result <- st.Run(context.Background()) }()

	var session *csms.Session
	select {
	case session = <-connected:
	case <-time.After(2 * time.Second):
		t.Fatal("station did not connect")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	waitConnected(t, st)

	if _, err := station.Call[v16.HeartbeatRequest, v16.HeartbeatConfirmation](ctx, st, v16.HeartbeatRequest{}); err != nil {
		t.Fatal(err)
	}
	// The CSMS has no handler for this one.
	if _, err := station.Call[v16.AuthorizeRequest, v16.AuthorizeConfirmation](ctx, st, v16.AuthorizeRequest{IDTag: "tag"}); err == nil {
		t.Fatal("Authorize succeeded without a handler")
	}
	if _, err := csms.Call[v16.ResetRequest, v16.ResetConfirmation](ctx, session, v16.ResetRequest{Type: v16.ResetRequestTypeSoft}); err != nil {
		t.Fatal(err)
	}
	if _, err := csms.Call[v16.UnlockConnectorRequest, v16.UnlockConnectorConfirmation](ctx, session, v16.UnlockConnectorRequest{ConnectorID: 1}); err == nil {
		t.Fatal("UnlockConnector succeeded")
	}
	if _, err := csms.Call[v16.ClearCacheRequest, v16.ClearCacheConfirmation](ctx, session, v16.ClearCacheRequest{}); err == nil {
		t.Fatal("ClearCache succeeded without a handler")
	}

	st.Stop()
	select {
	case <-disconnected:
	case <-time.After(2 * time.Second):
		t.Fatal("station did not disconnect")
	}
	<-result

	assertLines(t, "logs", seen.logLines(), []string{
		"session.connected",
		"call.received Reset",
		"call.completed Reset",
		"call.received UnlockConnector",
		"call.rejected UnlockConnector InternalError handler_error",
		"call.received ClearCache",
		"call.rejected ClearCache NotImplemented action_not_registered",
		"session.disconnected stopped",
	})
	assertLines(t, "metrics", seen.metricLines(), []string{
		"session.connected",
		"outbound_call.sent Heartbeat",
		"outbound_call.completed Heartbeat",
		"outbound_call.sent Authorize",
		"outbound_call.failed Authorize NotImplemented",
		"call.received Reset",
		"call.completed Reset",
		"call.received UnlockConnector",
		"call.rejected UnlockConnector InternalError",
		"call.received ClearCache",
		"call.rejected ClearCache NotImplemented",
		"session.disconnected",
	})
	for _, record := range seen.logs {
		if record.Identity != "CP-001" || record.Version != protocol.OCPP16 {
			t.Errorf("record without the station's identity and version: %+v", record)
		}
	}
	if len(serverSide.logLines()) == 0 {
		t.Error("the server reported nothing to the same Logger type")
	}
}

func TestStationReportsConnectFailure(t *testing.T) {
	refusing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer refusing.Close()

	seen := &observer{}
	st, err := station.New(station.Config{
		URL: wsURL(refusing.URL), Identity: "CP-001", Version: protocol.OCPP16,
		Logger: seen, Metrics: seen,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Run(context.Background()); err == nil {
		t.Fatal("Run succeeded")
	}
	assertLines(t, "logs", seen.logLines(), []string{"session.connect_failed handshake_refused"})
	assertLines(t, "metrics", seen.metricLines(), []string{"session.connect_failed"})
}

func TestStationSurvivesPanickingLoggerAndMetrics(t *testing.T) {
	refusing := httptest.NewServer(http.NotFoundHandler())
	defer refusing.Close()
	st, err := station.New(station.Config{
		URL: wsURL(refusing.URL), Identity: "CP-001", Version: protocol.OCPP16,
		Logger:  protocol.LoggerFunc(func(context.Context, protocol.LogRecord) { panic("logger") }),
		Metrics: protocol.MetricsFunc(func(context.Context, protocol.MetricEvent) { panic("metrics") }),
	})
	if err != nil {
		t.Fatal(err)
	}
	var refused *station.HandshakeError
	if err := st.Run(context.Background()); !errors.As(err, &refused) {
		t.Fatalf("Run = %v, want the handshake error", err)
	}
}

// A handler that outlives CallTimeout cannot send its result any more. The
// CSMS must still get the answer that is reported.
func TestStationAnswersWhenTheResultCannotBeSent(t *testing.T) {
	connected := make(chan *csms.Session, 1)
	server, err := csms.New(csms.Config{Versions: []protocol.Version{protocol.OCPP16}, OnConnect: func(session *csms.Session) { connected <- session }})
	if err != nil {
		t.Fatal(err)
	}
	httpServer := httptest.NewServer(server)
	defer httpServer.Close()
	st, err := station.New(station.Config{URL: wsURL(httpServer.URL), Identity: "CP-001", Version: protocol.OCPP16, CallTimeout: 50 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	if err := station.Handle(st, func(context.Context, v16.ResetRequest) (v16.ResetConfirmation, error) {
		time.Sleep(100 * time.Millisecond)
		return v16.ResetConfirmation{Status: v16.ResetConfirmationStatusAccepted}, nil
	}); err != nil {
		t.Fatal(err)
	}
	runInBackground(t, st)
	session := <-connected
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_, err = csms.Call[v16.ResetRequest, v16.ResetConfirmation](ctx, session, v16.ResetRequest{Type: v16.ResetRequestTypeSoft})
	var remote *csms.RemoteCallError
	if !errors.As(err, &remote) || remote.Code != protocol.InternalError {
		t.Fatalf("Reset = %v, want an InternalError CALLERROR", err)
	}
}

// How long a connection lasted does not include waiting for handlers to finish
// after it ended.
func TestStationDisconnectDurationExcludesHandlerWait(t *testing.T) {
	connected := make(chan *csms.Session, 1)
	server, err := csms.New(csms.Config{Versions: []protocol.Version{protocol.OCPP16}, OnConnect: func(session *csms.Session) { connected <- session }})
	if err != nil {
		t.Fatal(err)
	}
	httpServer := httptest.NewServer(server)
	defer httpServer.Close()
	durations := make(chan time.Duration, 1)
	st, err := station.New(station.Config{
		URL: wsURL(httpServer.URL), Identity: "CP-001", Version: protocol.OCPP16,
		Metrics: protocol.MetricsFunc(func(_ context.Context, event protocol.MetricEvent) {
			if event.Type == protocol.MetricSessionDisconnected {
				durations <- event.Duration
			}
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	running := make(chan struct{})
	if err := station.Handle(st, func(context.Context, v16.ResetRequest) (v16.ResetConfirmation, error) {
		close(running)
		time.Sleep(time.Second) // ignores cancellation
		return v16.ResetConfirmation{Status: v16.ResetConfirmationStatusAccepted}, nil
	}); err != nil {
		t.Fatal(err)
	}
	started := time.Now()
	runInBackground(t, st)
	session := <-connected
	go func() {
		_, _ = csms.Call[v16.ResetRequest, v16.ResetConfirmation](context.Background(), session, v16.ResetRequest{Type: v16.ResetRequestTypeSoft})
	}()
	<-running
	st.Stop()
	ended := time.Since(started)
	select {
	case lasted := <-durations:
		if lasted > ended+500*time.Millisecond {
			t.Errorf("Duration = %v for a connection that ended after %v", lasted, ended)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no disconnect reported")
	}
}
