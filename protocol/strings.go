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
