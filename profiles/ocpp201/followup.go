package ocpp201

// Requests that make the Charging Station report back later. While it is
// Pending, those reports are accepted only if it was asked through these.

import (
	"context"

	"github.com/seanlee0923/ocpp/csms"
	"github.com/seanlee0923/ocpp/v201"
)

// CallGetLog also admits the LogStatusNotification that follows.
func (profile *Profile) CallGetLog(ctx context.Context, session *csms.Session, request v201.GetLogRequest) (v201.GetLogConfirmation, error) {
	return callRequesting(profile, ctx, session, request, "LogStatusNotification", func(confirmation v201.GetLogConfirmation) bool {
		return confirmation.Status == v201.GetLogConfirmationLogStatusEnumAccepted || confirmation.Status == v201.GetLogConfirmationLogStatusEnumAcceptedCanceled
	})
}

// CallUpdateFirmware also admits the FirmwareStatusNotification that follows.
func (profile *Profile) CallUpdateFirmware(ctx context.Context, session *csms.Session, request v201.UpdateFirmwareRequest) (v201.UpdateFirmwareConfirmation, error) {
	return callRequesting(profile, ctx, session, request, "FirmwareStatusNotification", func(confirmation v201.UpdateFirmwareConfirmation) bool {
		return confirmation.Status == v201.UpdateFirmwareConfirmationUpdateFirmwareStatusEnumAccepted || confirmation.Status == v201.UpdateFirmwareConfirmationUpdateFirmwareStatusEnumAcceptedCanceled
	})
}

// CallPublishFirmware also admits the PublishFirmwareStatusNotification that follows.
func (profile *Profile) CallPublishFirmware(ctx context.Context, session *csms.Session, request v201.PublishFirmwareRequest) (v201.PublishFirmwareConfirmation, error) {
	return callRequesting(profile, ctx, session, request, "PublishFirmwareStatusNotification", func(confirmation v201.PublishFirmwareConfirmation) bool {
		return confirmation.Status == v201.PublishFirmwareConfirmationGenericStatusEnumAccepted
	})
}

// CallGetChargingProfiles also admits the ReportChargingProfiles that follows.
func (profile *Profile) CallGetChargingProfiles(ctx context.Context, session *csms.Session, request v201.GetChargingProfilesRequest) (v201.GetChargingProfilesConfirmation, error) {
	return callRequesting(profile, ctx, session, request, "ReportChargingProfiles", func(confirmation v201.GetChargingProfilesConfirmation) bool {
		return confirmation.Status == v201.GetChargingProfilesConfirmationGetChargingProfileStatusEnumAccepted
	})
}
