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
