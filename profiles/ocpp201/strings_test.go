package ocpp201

import (
	"fmt"
	"testing"
)

func TestEnumStrings(t *testing.T) {
	for want, value := range map[string]fmt.Stringer{
		"unknown":               RegistrationUnknown,
		"accepted":              RegistrationAccepted,
		"pending":               RegistrationPending,
		"rejected":              RegistrationRejected,
		"RegistrationState(99)": RegistrationState(99),
	} {
		if got := value.String(); got != want {
			t.Errorf("%T: String() = %q, want %q", value, got, want)
		}
	}
}
