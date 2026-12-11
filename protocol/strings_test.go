package protocol

import (
	"fmt"
	"testing"
)

func TestEnumStrings(t *testing.T) {
	for want, value := range map[string]fmt.Stringer{
		"session.connect_failed": MetricSessionConnectFailed,
		"MetricEventType(99)":    MetricEventType(99),
		"LogLevel(99)":           LogLevel(99),
		"CALL":                   CallType,
		"CALLRESULT":             CallResultType,
		"CALLERROR":              CallErrorType,
		"CALLRESULTERROR":        CallResultErrorType,
		"SEND":                   SendType,
		"request":                RequestPayload,
		"confirmation":           ConfirmationPayload,
		"MessageTypeID(99)":      MessageTypeID(99),
		"PayloadDirection(99)":   PayloadDirection(99),
	} {
		if got := value.String(); got != want {
			t.Errorf("%T: String() = %q, want %q", value, got, want)
		}
	}
}
