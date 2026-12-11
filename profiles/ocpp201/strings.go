package ocpp201

import "fmt"

// String returns a name for logs, such as "unknown".
func (v RegistrationState) String() string {
	switch v {
	case RegistrationUnknown:
		return "unknown"
	case RegistrationAccepted:
		return "accepted"
	case RegistrationPending:
		return "pending"
	case RegistrationRejected:
		return "rejected"
	default:
		return fmt.Sprintf("RegistrationState(%d)", uint32(v))
	}
}
