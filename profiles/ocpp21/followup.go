package ocpp21

// Requests that make the Charging Station report back later. While it is
// Pending, those reports are accepted only if it was asked through these.

import (
	"context"

	"github.com/seanlee0923/ocpp/csms"
	"github.com/seanlee0923/ocpp/v21"
)

// CallGetLog also admits the LogStatusNotification that follows.
func (profile *Profile) CallGetLog(ctx context.Context, session *csms.Session, request v21.GetLogRequest) (v21.GetLogConfirmation, error) {
	return callRequesting(profile, ctx, session, request, "LogStatusNotification", func(confirmation v21.GetLogConfirmation) bool {
		return confirmation.Status == v21.GetLogConfirmationLogStatusEnumAccepted || confirmation.Status == v21.GetLogConfirmationLogStatusEnumAcceptedCanceled
	})
}

// CallUpdateFirmware also admits the FirmwareStatusNotification that follows.
func (profile *Profile) CallUpdateFirmware(ctx context.Context, session *csms.Session, request v21.UpdateFirmwareRequest) (v21.UpdateFirmwareConfirmation, error) {
	return callRequesting(profile, ctx, session, request, "FirmwareStatusNotification", func(confirmation v21.UpdateFirmwareConfirmation) bool {
		return confirmation.Status == v21.UpdateFirmwareConfirmationUpdateFirmwareStatusEnumAccepted || confirmation.Status == v21.UpdateFirmwareConfirmationUpdateFirmwareStatusEnumAcceptedCanceled
	})
}

// CallPublishFirmware also admits the PublishFirmwareStatusNotification that follows.
func (profile *Profile) CallPublishFirmware(ctx context.Context, session *csms.Session, request v21.PublishFirmwareRequest) (v21.PublishFirmwareConfirmation, error) {
	return callRequesting(profile, ctx, session, request, "PublishFirmwareStatusNotification", func(confirmation v21.PublishFirmwareConfirmation) bool {
		return confirmation.Status == v21.PublishFirmwareConfirmationGenericStatusEnumAccepted
	})
}

// CallGetChargingProfiles also admits the ReportChargingProfiles that follows.
func (profile *Profile) CallGetChargingProfiles(ctx context.Context, session *csms.Session, request v21.GetChargingProfilesRequest) (v21.GetChargingProfilesConfirmation, error) {
	return callRequesting(profile, ctx, session, request, "ReportChargingProfiles", func(confirmation v21.GetChargingProfilesConfirmation) bool {
		return confirmation.Status == v21.GetChargingProfilesConfirmationGetChargingProfileStatusEnumAccepted
	})
}

// CallGetDERControl also admits the ReportDERControl that follows.
func (profile *Profile) CallGetDERControl(ctx context.Context, session *csms.Session, request v21.GetDERControlRequest) (v21.GetDERControlConfirmation, error) {
	return callRequesting(profile, ctx, session, request, "ReportDERControl", func(confirmation v21.GetDERControlConfirmation) bool {
		return confirmation.Status == v21.GetDERControlConfirmationDERControlStatusEnumAccepted
	})
}
