package ocpp16

// Requests that make the Charging Station report back later. While it is
// Pending, those reports are accepted only if it was asked through these.

import (
	"context"

	"github.com/seanlee0923/ocpp/csms"
	"github.com/seanlee0923/ocpp/v16"
)

// CallGetLog also admits the LogStatusNotification that follows.
func (profile *Profile) CallGetLog(ctx context.Context, session *csms.Session, request v16.GetLogRequest) (v16.GetLogConfirmation, error) {
	return callRequesting(profile, ctx, session, request, "LogStatusNotification", func(confirmation v16.GetLogConfirmation) bool {
		return confirmation.Status == v16.GetLogConfirmationStatusAccepted || confirmation.Status == v16.GetLogConfirmationStatusAcceptedCanceled
	})
}

// CallUpdateFirmware also admits the FirmwareStatusNotification that follows.
func (profile *Profile) CallUpdateFirmware(ctx context.Context, session *csms.Session, request v16.UpdateFirmwareRequest) (v16.UpdateFirmwareConfirmation, error) {
	return callRequesting(profile, ctx, session, request, "FirmwareStatusNotification", func(_ v16.UpdateFirmwareConfirmation) bool {
		return true
	})
}

// CallSignedUpdateFirmware also admits the SignedFirmwareStatusNotification that follows.
func (profile *Profile) CallSignedUpdateFirmware(ctx context.Context, session *csms.Session, request v16.SignedUpdateFirmwareRequest) (v16.SignedUpdateFirmwareConfirmation, error) {
	return callRequesting(profile, ctx, session, request, "SignedFirmwareStatusNotification", func(confirmation v16.SignedUpdateFirmwareConfirmation) bool {
		return confirmation.Status == v16.SignedUpdateFirmwareConfirmationStatusAccepted || confirmation.Status == v16.SignedUpdateFirmwareConfirmationStatusAcceptedCanceled
	})
}
