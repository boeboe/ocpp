package protocol

import "fmt"

// String returns a name for logs, such as "CALL".
func (v MessageTypeID) String() string {
	switch v {
	case CallType:
		return "CALL"
	case CallResultType:
		return "CALLRESULT"
	case CallErrorType:
		return "CALLERROR"
	case CallResultErrorType:
		return "CALLRESULTERROR"
	case SendType:
		return "SEND"
	default:
		return fmt.Sprintf("MessageTypeID(%d)", int(v))
	}
}

// String returns a name for logs, such as "request".
func (v PayloadDirection) String() string {
	switch v {
	case RequestPayload:
		return "request"
	case ConfirmationPayload:
		return "confirmation"
	default:
		return fmt.Sprintf("PayloadDirection(%d)", uint32(v))
	}
}

// String returns a name for logs, such as "session.connected".
func (v MetricEventType) String() string {
	switch v {
	case MetricSessionConnected:
		return "session.connected"
	case MetricSessionDisconnected:
		return "session.disconnected"
	case MetricCallReceived:
		return "call.received"
	case MetricCallCompleted:
		return "call.completed"
	case MetricCallRejected:
		return "call.rejected"
	case MetricSendReceived:
		return "send.received"
	case MetricSendCompleted:
		return "send.completed"
	case MetricSendDropped:
		return "send.dropped"
	case MetricOutboundCallRejected:
		return "outbound_call.rejected"
	case MetricOutboundCallSent:
		return "outbound_call.sent"
	case MetricOutboundCallCompleted:
		return "outbound_call.completed"
	case MetricOutboundCallFailed:
		return "outbound_call.failed"
	case MetricOutboundCallTimeout:
		return "outbound_call.timeout"
	case MetricOutboundCallCanceled:
		return "outbound_call.canceled"
	case MetricSessionConnectFailed:
		return "session.connect_failed"
	default:
		return fmt.Sprintf("MetricEventType(%d)", uint32(v))
	}
}

// String returns a name for logs, such as "debug".
func (v LogLevel) String() string {
	switch v {
	case LogDebug:
		return "debug"
	case LogInfo:
		return "info"
	case LogWarn:
		return "warn"
	case LogError:
		return "error"
	default:
		return fmt.Sprintf("LogLevel(%d)", uint32(v))
	}
}
