package ocpp16

import (
	"context"

	"github.com/seanlee0923/ocpp/csms"
	"github.com/seanlee0923/ocpp/v16"
)

type FirmwareStatusNotificationHandler func(context.Context, *csms.Session, v16.FirmwareStatusNotificationRequest) (v16.FirmwareStatusNotificationConfirmation, error)

func (profile *Profile) HandleFirmwareStatusNotification(handler FirmwareStatusNotificationHandler) error {
	return csms.Handle(profile.router, csms.TypedHandler[v16.FirmwareStatusNotificationRequest, v16.FirmwareStatusNotificationConfirmation](handler))
}

func (profile *Profile) CallClearChargingProfile(ctx context.Context, session *csms.Session, request v16.ClearChargingProfileRequest) (v16.ClearChargingProfileConfirmation, error) {
	return callBooted[v16.ClearChargingProfileRequest, v16.ClearChargingProfileConfirmation](profile, ctx, session, request)
}

func (profile *Profile) CallSetChargingProfile(ctx context.Context, session *csms.Session, request v16.SetChargingProfileRequest) (v16.SetChargingProfileConfirmation, error) {
	return callBooted[v16.SetChargingProfileRequest, v16.SetChargingProfileConfirmation](profile, ctx, session, request)
}

func (profile *Profile) CallUpdateFirmware(ctx context.Context, session *csms.Session, request v16.UpdateFirmwareRequest) (v16.UpdateFirmwareConfirmation, error) {
	return callBooted[v16.UpdateFirmwareRequest, v16.UpdateFirmwareConfirmation](profile, ctx, session, request)
}
