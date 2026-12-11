package protocol

import (
	"context"
	"time"
)

// This file defines what csms and station report to an application's logger
// and metrics, so that one implementation serves both.

type LogLevel uint8

const (
	LogDebug LogLevel = iota + 1
	LogInfo
	LogWarn
	LogError
)

type LogEvent string

const (
	LogSessionConnected    LogEvent = "session.connected"
	LogSessionDisconnected LogEvent = "session.disconnected"
	// LogSessionConnectFailed is reported by a Station whose attempt to
	// connect failed.
	LogSessionConnectFailed LogEvent = "session.connect_failed"
	LogCallReceived         LogEvent = "call.received"
	LogCallCompleted        LogEvent = "call.completed"
	LogCallRejected         LogEvent = "call.rejected"
	LogCallAfterFailed      LogEvent = "call.after_failed"
	LogSendReceived         LogEvent = "send.received"
	LogSendCompleted        LogEvent = "send.completed"
	LogSendDropped          LogEvent = "send.dropped"
	LogMessageIgnored       LogEvent = "message.ignored"
	LogCallResultError      LogEvent = "call.result_error"
	LogFrameHookFailed      LogEvent = "frame.hook_failed"
)

// LogRecord contains protocol metadata only. Payloads, credentials,
// certificates, idTokens and handler error text are intentionally omitted.
type LogRecord struct {
	Level LogLevel
	Event LogEvent
	// Identity is the Charging Station's identity, on either side.
	Identity    string
	Version     Version
	MessageType MessageTypeID
	MessageID   string
	Action      string
	ErrorCode   ErrorCode
	Reason      string
}

// Logger receives LogRecords. It is called synchronously and must be safe for
// concurrent use.
type Logger interface {
	Log(context.Context, LogRecord)
}

type LoggerFunc func(context.Context, LogRecord)

func (f LoggerFunc) Log(ctx context.Context, record LogRecord) { f(ctx, record) }

type MetricEventType uint8

const (
	// MetricSessionConnected is recorded before any message of the
	// connection is processed. A csms.Server delivers events out of order, so
	// an implementation must not assume it arrives first.
	MetricSessionConnected MetricEventType = iota + 1
	// MetricSessionDisconnected carries Duration equal to how long the
	// connection lasted.
	MetricSessionDisconnected
	MetricCallReceived
	// MetricCallCompleted carries Duration for validation, handler
	// execution, and the CALLRESULT write.
	MetricCallCompleted
	// MetricCallRejected carries Duration and ErrorCode.
	MetricCallRejected
	MetricSendReceived
	MetricSendCompleted
	MetricSendDropped
	// MetricOutboundCallRejected fires when Call is rejected before a CALL
	// frame is ever sent because MaxPendingCalls was reached. Duration is
	// always zero.
	MetricOutboundCallRejected
	// MetricOutboundCallSent fires once the CALL frame has been written.
	// Duration is always zero.
	MetricOutboundCallSent
	// MetricOutboundCallCompleted carries Duration measured from just after
	// the call was admitted into the pending-call table (i.e. it includes
	// waiting for earlier calls and CALL marshal/write time, not strictly the interval after
	// MetricOutboundCallSent) to a valid CALLRESULT.
	MetricOutboundCallCompleted
	// MetricOutboundCallFailed covers a remote CALLERROR, an undecodable or
	// invalid confirmation, a transport write failure unrelated to context
	// cancellation, and the connection closing while the call was pending.
	// ErrorCode is set only for a remote CALLERROR. It therefore also fires
	// for every pending call during an ordinary shutdown.
	MetricOutboundCallFailed
	// MetricOutboundCallTimeout fires when the call's context deadline
	// expires, including when that deadline has already passed at the
	// moment the CALL frame is written. It cannot distinguish the configured
	// CallTimeout from a deadline the caller supplied on its own context.
	MetricOutboundCallTimeout
	// MetricOutboundCallCanceled fires when the caller's context is canceled
	// while the call is pending. If that context is tied to a csms
	// Session.Context(), the session closing is reported here too, not as
	// MetricOutboundCallFailed.
	MetricOutboundCallCanceled
	// MetricSessionConnectFailed is recorded by a Station whose attempt to
	// connect failed. Duration is how long the attempt took.
	MetricSessionConnectFailed
)

// MetricEvent describes one measurable protocol event. Unlike LogRecord, it
// is not meant for human-readable diagnostics: it carries Duration for
// latency observation and has no free-form reason text, so implementations
// can use Type/Action/Version/ErrorCode directly as low-cardinality metric
// labels. Identity is deliberately not in that list — see its own comment.
type MetricEvent struct {
	Type MetricEventType
	// Identity is the charging station's identity. Avoid using it as a metric
	// label in a large deployment: every station creates its own time series.
	// See examples/prometheus-hook.
	Identity    string
	Version     Version
	MessageType MessageTypeID
	Action      string
	Duration    time.Duration
	ErrorCode   ErrorCode
}

// Metrics receives MetricEvent notifications for connection, CALL, and SEND
// lifecycle events.
//
// Record must be safe for concurrent use, should only aggregate, without
// per-event I/O, and must return. A csms.Server calls it from a pool of
// workers, so events may arrive out of order, and drops events if they fall
// behind. A Station calls it synchronously, so a slow Record slows the
// Station down.
//
// The context is always context.Background(), because the contexts behind
// events such as a timeout or shutdown are already canceled.
type Metrics interface {
	Record(context.Context, MetricEvent)
}

type MetricsFunc func(context.Context, MetricEvent)

func (f MetricsFunc) Record(ctx context.Context, event MetricEvent) { f(ctx, event) }
