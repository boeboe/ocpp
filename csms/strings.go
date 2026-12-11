package csms

import "fmt"

// String returns a name for logs, such as "active".
func (v SessionState) String() string {
	switch v {
	case SessionActive:
		return "active"
	case SessionClosing:
		return "closing"
	case SessionClosed:
		return "closed"
	default:
		return fmt.Sprintf("SessionState(%d)", uint32(v))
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

// String returns a name for logs, such as "unsecured".
func (v SecurityProfile) String() string {
	switch v {
	case SecurityProfileUnsecured:
		return "unsecured"
	case SecurityProfileBasicAuth:
		return "basic_auth"
	case SecurityProfileTLSBasicAuth:
		return "tls_basic_auth"
	case SecurityProfileTLSClientCertificate:
		return "tls_client_certificate"
	default:
		return fmt.Sprintf("SecurityProfile(%d)", uint32(v))
	}
}

// String returns a name for logs, such as "reject_new".
func (v DuplicateSessionDecision) String() string {
	switch v {
	case RejectNewSession:
		return "reject_new"
	case ReplaceExistingSession:
		return "replace_existing"
	default:
		return fmt.Sprintf("DuplicateSessionDecision(%d)", uint32(v))
	}
}
