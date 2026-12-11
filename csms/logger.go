package csms

import (
	"context"

	"github.com/seanlee0923/ocpp/protocol"
)

// The logging types are defined in protocol so that a Server and a
// station.Station can share a Logger.
type (
	LogLevel   = protocol.LogLevel
	LogEvent   = protocol.LogEvent
	LogRecord  = protocol.LogRecord
	Logger     = protocol.Logger
	LoggerFunc = protocol.LoggerFunc
)

const (
	LogDebug = protocol.LogDebug
	LogInfo  = protocol.LogInfo
	LogWarn  = protocol.LogWarn
	LogError = protocol.LogError
)

const (
	LogSessionConnected    = protocol.LogSessionConnected
	LogSessionDisconnected = protocol.LogSessionDisconnected
	// LogSessionConnectFailed is reported only by a station.Station.
	LogSessionConnectFailed = protocol.LogSessionConnectFailed
	LogCallReceived         = protocol.LogCallReceived
	LogCallCompleted        = protocol.LogCallCompleted
	LogCallRejected         = protocol.LogCallRejected
	LogCallAfterFailed      = protocol.LogCallAfterFailed
	LogSendReceived         = protocol.LogSendReceived
	LogSendCompleted        = protocol.LogSendCompleted
	LogSendDropped          = protocol.LogSendDropped
	LogMessageIgnored       = protocol.LogMessageIgnored
	LogCallResultError      = protocol.LogCallResultError
	LogFrameHookFailed      = protocol.LogFrameHookFailed
)

func (s *Server) log(ctx context.Context, record LogRecord) {
	if s.config.Logger == nil {
		return
	}
	// A diagnostic hook must not be able to take down the protocol server.
	defer func() { _ = recover() }()
	s.config.Logger.Log(ctx, record)
}

func sessionLogRecord(session *Session, level LogLevel, event LogEvent) LogRecord {
	return LogRecord{Level: level, Event: event, Identity: session.Identity(), Version: session.Version()}
}
