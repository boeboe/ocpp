package ocpp16

// Messages added by the OCA white paper "Improved security for OCPP 1.6-J".

import (
	"context"

	"github.com/seanlee0923/ocpp/csms"
	"github.com/seanlee0923/ocpp/v16"
)

type SignCertificateHandler func(context.Context, *csms.Session, v16.SignCertificateRequest) (v16.SignCertificateConfirmation, error)
type SecurityEventNotificationHandler func(context.Context, *csms.Session, v16.SecurityEventNotificationRequest) (v16.SecurityEventNotificationConfirmation, error)
type LogStatusNotificationHandler func(context.Context, *csms.Session, v16.LogStatusNotificationRequest) (v16.LogStatusNotificationConfirmation, error)
type SignedFirmwareStatusNotificationHandler func(context.Context, *csms.Session, v16.SignedFirmwareStatusNotificationRequest) (v16.SignedFirmwareStatusNotificationConfirmation, error)

// HandleSignCertificate registers the Charging Station's certificate signing
// request. The confirmation only says whether the request will be processed;
// send the signed certificate afterwards with CallCertificateSigned.
func (profile *Profile) HandleSignCertificate(handler SignCertificateHandler) error {
	return csms.Handle(profile.router, csms.TypedHandler[v16.SignCertificateRequest, v16.SignCertificateConfirmation](handler))
}

func (profile *Profile) HandleSecurityEventNotification(handler SecurityEventNotificationHandler) error {
	return csms.Handle(profile.router, csms.TypedHandler[v16.SecurityEventNotificationRequest, v16.SecurityEventNotificationConfirmation](handler))
}

// HandleLogStatusNotification registers progress reports of a log upload
// requested with CallGetLog.
func (profile *Profile) HandleLogStatusNotification(handler LogStatusNotificationHandler) error {
	return csms.Handle(profile.router, csms.TypedHandler[v16.LogStatusNotificationRequest, v16.LogStatusNotificationConfirmation](handler))
}

// HandleSignedFirmwareStatusNotification registers progress reports of a
// firmware update requested with CallSignedUpdateFirmware.
func (profile *Profile) HandleSignedFirmwareStatusNotification(handler SignedFirmwareStatusNotificationHandler) error {
	return csms.Handle(profile.router, csms.TypedHandler[v16.SignedFirmwareStatusNotificationRequest, v16.SignedFirmwareStatusNotificationConfirmation](handler))
}

// CallExtendedTriggerMessage asks the Charging Station to send a message,
// including a certificate signing request. While it is Pending, that message
// is accepted.
func (profile *Profile) CallExtendedTriggerMessage(ctx context.Context, session *csms.Session, request v16.ExtendedTriggerMessageRequest) (v16.ExtendedTriggerMessageConfirmation, error) {
	return callRequesting(profile, ctx, session, request, extendedTriggeredAction(request.RequestedMessage), func(confirmation v16.ExtendedTriggerMessageConfirmation) bool {
		return confirmation.Status == v16.ExtendedTriggerMessageConfirmationStatusAccepted
	})
}

// extendedTriggeredAction maps an ExtendedTriggerMessage value to the action
// it makes the Charging Station send.
func extendedTriggeredAction(requested v16.ExtendedTriggerMessageRequestRequestedMessage) string {
	switch requested {
	case v16.ExtendedTriggerMessageRequestRequestedMessageSignChargePointCertificate:
		return "SignCertificate"
	case v16.ExtendedTriggerMessageRequestRequestedMessageFirmwareStatusNotification:
		return "SignedFirmwareStatusNotification"
	default:
		return string(requested)
	}
}

func (profile *Profile) CallCertificateSigned(ctx context.Context, session *csms.Session, request v16.CertificateSignedRequest) (v16.CertificateSignedConfirmation, error) {
	return callBooted[v16.CertificateSignedRequest, v16.CertificateSignedConfirmation](profile, ctx, session, request)
}

func (profile *Profile) CallInstallCertificate(ctx context.Context, session *csms.Session, request v16.InstallCertificateRequest) (v16.InstallCertificateConfirmation, error) {
	return callBooted[v16.InstallCertificateRequest, v16.InstallCertificateConfirmation](profile, ctx, session, request)
}

func (profile *Profile) CallGetInstalledCertificateIds(ctx context.Context, session *csms.Session, request v16.GetInstalledCertificateIdsRequest) (v16.GetInstalledCertificateIdsConfirmation, error) {
	return callBooted[v16.GetInstalledCertificateIdsRequest, v16.GetInstalledCertificateIdsConfirmation](profile, ctx, session, request)
}

func (profile *Profile) CallDeleteCertificate(ctx context.Context, session *csms.Session, request v16.DeleteCertificateRequest) (v16.DeleteCertificateConfirmation, error) {
	return callBooted[v16.DeleteCertificateRequest, v16.DeleteCertificateConfirmation](profile, ctx, session, request)
}
