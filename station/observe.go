package station

import (
	"context"
	"errors"
	"time"

	"github.com/seanlee0923/ocpp/protocol"
)

// log passes record to Config.Logger, filling in whose it is.
func (s *Station) log(record protocol.LogRecord) {
	if s.config.Logger == nil {
		return
	}
	record.Identity, record.Version = s.config.Identity, s.config.Version
	// A diagnostic hook must not be able to take down the Station.
	defer func() { _ = recover() }()
	s.config.Logger.Log(context.Background(), record)
}

// record passes event to Config.Metrics, filling in whose it is.
func (s *Station) record(event protocol.MetricEvent) {
	if s.config.Metrics == nil {
		return
	}
	event.Identity, event.Version = s.config.Identity, s.config.Version
	defer func() { _ = recover() }()
	s.config.Metrics.Record(context.Background(), event)
}

func (s *Station) observeConnected() {
	s.log(protocol.LogRecord{Level: protocol.LogInfo, Event: protocol.LogSessionConnected})
	s.record(protocol.MetricEvent{Type: protocol.MetricSessionConnected})
}

func (s *Station) observeDisconnected(cause error, lasted time.Duration) {
	record := protocol.LogRecord{Level: protocol.LogInfo, Event: protocol.LogSessionDisconnected}
	switch {
	case errors.Is(cause, ErrStopped):
		record.Reason = "stopped"
	case errors.Is(cause, ErrReconnectRequested):
		record.Reason = "reconnect_requested"
	case errors.Is(cause, context.Canceled), errors.Is(cause, context.DeadlineExceeded):
		record.Reason = "context_done"
	case errors.Is(cause, ErrPongTimeout):
		record.Level, record.Reason = protocol.LogWarn, "pong_timeout"
	default:
		record.Level, record.Reason = protocol.LogWarn, "connection_error"
	}
	s.log(record)
	s.record(protocol.MetricEvent{Type: protocol.MetricSessionDisconnected, Duration: lasted})
}

func (s *Station) observeConnectFailed(cause error, took time.Duration) {
	record := protocol.LogRecord{Level: protocol.LogWarn, Event: protocol.LogSessionConnectFailed, Reason: "connection_error"}
	var refused *HandshakeError
	if errors.As(cause, &refused) {
		record.Reason = "handshake_refused"
	}
	s.log(record)
	s.record(protocol.MetricEvent{Type: protocol.MetricSessionConnectFailed, Duration: took})
}

// inboundCall reports what happens to one CALL from the CSMS.
type inboundCall struct {
	station *Station
	call    protocol.Call
	start   time.Time
}

func (s *Station) observeCall(call protocol.Call) inboundCall {
	return inboundCall{station: s, call: call, start: time.Now()}
}

func (c inboundCall) log(level protocol.LogLevel, event protocol.LogEvent, code protocol.ErrorCode, reason string) {
	c.station.log(protocol.LogRecord{
		Level: level, Event: event, MessageType: protocol.CallType,
		MessageID: c.call.ID, Action: c.call.Action, ErrorCode: code, Reason: reason,
	})
}

func (c inboundCall) record(eventType protocol.MetricEventType, code protocol.ErrorCode) {
	event := protocol.MetricEvent{Type: eventType, MessageType: protocol.CallType, Action: c.call.Action, ErrorCode: code}
	if eventType != protocol.MetricCallReceived {
		event.Duration = time.Since(c.start)
	}
	c.station.record(event)
}

func (c inboundCall) received() {
	c.log(protocol.LogDebug, protocol.LogCallReceived, "", "")
	c.record(protocol.MetricCallReceived, "")
}

func (c inboundCall) completed() {
	c.log(protocol.LogDebug, protocol.LogCallCompleted, "", "")
	c.record(protocol.MetricCallCompleted, "")
}

func (c inboundCall) rejected(level protocol.LogLevel, code protocol.ErrorCode, reason string) {
	c.log(level, protocol.LogCallRejected, code, reason)
	c.record(protocol.MetricCallRejected, code)
}

// contextOutcome classifies an outbound Call that ended with err, the error of
// its context, which is nil if something else ended it.
func contextOutcome(err error) protocol.MetricEventType {
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return protocol.MetricOutboundCallTimeout
	case errors.Is(err, context.Canceled):
		return protocol.MetricOutboundCallCanceled
	default:
		return protocol.MetricOutboundCallFailed
	}
}
