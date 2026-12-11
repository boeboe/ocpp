package ocpp21

import (
	"context"

	"github.com/seanlee0923/ocpp/csms"
	"github.com/seanlee0923/ocpp/v21"
)

type DataTransferHandler func(context.Context, *csms.Session, v21.DataTransferRequest) (v21.DataTransferConfirmation, error)
type LogStatusNotificationHandler func(context.Context, *csms.Session, v21.LogStatusNotificationRequest) (v21.LogStatusNotificationConfirmation, error)
type SecurityEventNotificationHandler func(context.Context, *csms.Session, v21.SecurityEventNotificationRequest) (v21.SecurityEventNotificationConfirmation, error)
type BootNotificationAfterHandler func(context.Context, *csms.Session, v21.BootNotificationRequest, v21.BootNotificationConfirmation) error

// HandleBootNotificationAfter appends a callback that runs after a successful
// BootNotification CALLRESULT write. Multiple callbacks run in registration
// order; their errors are diagnostic because the response is already sent.
func (profile *Profile) HandleBootNotificationAfter(handler BootNotificationAfterHandler) error {
	return csms.HandleAfter(profile.router, csms.TypedAfterHandler[v21.BootNotificationRequest, v21.BootNotificationConfirmation](handler))
}

// HandleDataTransfer registers the Charging Station to CSMS direction. Use
// CallDataTransfer for the opposite direction.
func (profile *Profile) HandleDataTransfer(handler DataTransferHandler) error {
	return csms.Handle(profile.router, csms.TypedHandler[v21.DataTransferRequest, v21.DataTransferConfirmation](handler))
}

func (profile *Profile) HandleLogStatusNotification(handler LogStatusNotificationHandler) error {
	return csms.Handle(profile.router, csms.TypedHandler[v21.LogStatusNotificationRequest, v21.LogStatusNotificationConfirmation](handler))
}

func (profile *Profile) HandleSecurityEventNotification(handler SecurityEventNotificationHandler) error {
	return csms.Handle(profile.router, csms.TypedHandler[v21.SecurityEventNotificationRequest, v21.SecurityEventNotificationConfirmation](handler))
}

func (profile *Profile) CallChangeAvailability(ctx context.Context, session *csms.Session, request v21.ChangeAvailabilityRequest) (v21.ChangeAvailabilityConfirmation, error) {
	return callBooted[v21.ChangeAvailabilityRequest, v21.ChangeAvailabilityConfirmation](profile, ctx, session, request)
}

func (profile *Profile) CallDataTransfer(ctx context.Context, session *csms.Session, request v21.DataTransferRequest) (v21.DataTransferConfirmation, error) {
	return callBooted[v21.DataTransferRequest, v21.DataTransferConfirmation](profile, ctx, session, request)
}

func (profile *Profile) CallGetLog(ctx context.Context, session *csms.Session, request v21.GetLogRequest) (v21.GetLogConfirmation, error) {
	return callBooted[v21.GetLogRequest, v21.GetLogConfirmation](profile, ctx, session, request)
}

func (profile *Profile) CallUnlockConnector(ctx context.Context, session *csms.Session, request v21.UnlockConnectorRequest) (v21.UnlockConnectorConfirmation, error) {
	return callBooted[v21.UnlockConnectorRequest, v21.UnlockConnectorConfirmation](profile, ctx, session, request)
}
