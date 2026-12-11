package csms

import (
	"fmt"
	"testing"
)

func TestEnumStrings(t *testing.T) {
	for want, value := range map[string]fmt.Stringer{
		"active":                       SessionActive,
		"closing":                      SessionClosing,
		"closed":                       SessionClosed,
		"session.connected":            MetricSessionConnected,
		"session.disconnected":         MetricSessionDisconnected,
		"call.received":                MetricCallReceived,
		"call.completed":               MetricCallCompleted,
		"call.rejected":                MetricCallRejected,
		"send.received":                MetricSendReceived,
		"send.completed":               MetricSendCompleted,
		"send.dropped":                 MetricSendDropped,
		"outbound_call.rejected":       MetricOutboundCallRejected,
		"outbound_call.sent":           MetricOutboundCallSent,
		"outbound_call.completed":      MetricOutboundCallCompleted,
		"outbound_call.failed":         MetricOutboundCallFailed,
		"outbound_call.timeout":        MetricOutboundCallTimeout,
		"outbound_call.canceled":       MetricOutboundCallCanceled,
		"debug":                        LogDebug,
		"info":                         LogInfo,
		"warn":                         LogWarn,
		"error":                        LogError,
		"unsecured":                    SecurityProfileUnsecured,
		"basic_auth":                   SecurityProfileBasicAuth,
		"tls_basic_auth":               SecurityProfileTLSBasicAuth,
		"tls_client_certificate":       SecurityProfileTLSClientCertificate,
		"reject_new":                   RejectNewSession,
		"replace_existing":             ReplaceExistingSession,
		"SessionState(99)":             SessionState(99),
		"MetricEventType(99)":          MetricEventType(99),
		"LogLevel(99)":                 LogLevel(99),
		"SecurityProfile(99)":          SecurityProfile(99),
		"DuplicateSessionDecision(99)": DuplicateSessionDecision(99),
	} {
		if got := value.String(); got != want {
			t.Errorf("%T: String() = %q, want %q", value, got, want)
		}
	}
}
