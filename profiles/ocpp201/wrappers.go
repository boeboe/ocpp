package ocpp201

import (
	"context"

	"github.com/seanlee0923/ocpp/csms"
	"github.com/seanlee0923/ocpp/v201"
)

type ClearedChargingLimitHandler func(context.Context, *csms.Session, v201.ClearedChargingLimitRequest) (v201.ClearedChargingLimitConfirmation, error)
type DataTransferHandler func(context.Context, *csms.Session, v201.DataTransferRequest) (v201.DataTransferConfirmation, error)
type FirmwareStatusNotificationHandler func(context.Context, *csms.Session, v201.FirmwareStatusNotificationRequest) (v201.FirmwareStatusNotificationConfirmation, error)
type Get15118EVCertificateHandler func(context.Context, *csms.Session, v201.Get15118EVCertificateRequest) (v201.Get15118EVCertificateConfirmation, error)
type GetCertificateStatusHandler func(context.Context, *csms.Session, v201.GetCertificateStatusRequest) (v201.GetCertificateStatusConfirmation, error)
type LogStatusNotificationHandler func(context.Context, *csms.Session, v201.LogStatusNotificationRequest) (v201.LogStatusNotificationConfirmation, error)
type NotifyChargingLimitHandler func(context.Context, *csms.Session, v201.NotifyChargingLimitRequest) (v201.NotifyChargingLimitConfirmation, error)
type NotifyEVChargingNeedsHandler func(context.Context, *csms.Session, v201.NotifyEVChargingNeedsRequest) (v201.NotifyEVChargingNeedsConfirmation, error)
type NotifyEVChargingScheduleHandler func(context.Context, *csms.Session, v201.NotifyEVChargingScheduleRequest) (v201.NotifyEVChargingScheduleConfirmation, error)
type PublishFirmwareStatusNotificationHandler func(context.Context, *csms.Session, v201.PublishFirmwareStatusNotificationRequest) (v201.PublishFirmwareStatusNotificationConfirmation, error)
type ReportChargingProfilesHandler func(context.Context, *csms.Session, v201.ReportChargingProfilesRequest) (v201.ReportChargingProfilesConfirmation, error)
type SecurityEventNotificationHandler func(context.Context, *csms.Session, v201.SecurityEventNotificationRequest) (v201.SecurityEventNotificationConfirmation, error)
type SignCertificateHandler func(context.Context, *csms.Session, v201.SignCertificateRequest) (v201.SignCertificateConfirmation, error)
type BootNotificationAfterHandler func(context.Context, *csms.Session, v201.BootNotificationRequest, v201.BootNotificationConfirmation) error

// HandleBootNotificationAfter appends a callback that runs after a successful
// BootNotification CALLRESULT write. Multiple callbacks run in registration
// order; their errors are diagnostic because the response is already sent.
func (profile *Profile) HandleBootNotificationAfter(handler BootNotificationAfterHandler) error {
	return csms.HandleAfter(profile.router, csms.TypedAfterHandler[v201.BootNotificationRequest, v201.BootNotificationConfirmation](handler))
}

func (profile *Profile) HandleClearedChargingLimit(handler ClearedChargingLimitHandler) error {
	return csms.Handle(profile.router, csms.TypedHandler[v201.ClearedChargingLimitRequest, v201.ClearedChargingLimitConfirmation](handler))
}

// HandleDataTransfer registers the Charging Station to CSMS direction. Use
// CallDataTransfer for the opposite direction.
func (profile *Profile) HandleDataTransfer(handler DataTransferHandler) error {
	return csms.Handle(profile.router, csms.TypedHandler[v201.DataTransferRequest, v201.DataTransferConfirmation](handler))
}

func (profile *Profile) HandleFirmwareStatusNotification(handler FirmwareStatusNotificationHandler) error {
	return csms.Handle(profile.router, csms.TypedHandler[v201.FirmwareStatusNotificationRequest, v201.FirmwareStatusNotificationConfirmation](handler))
}

func (profile *Profile) HandleGet15118EVCertificate(handler Get15118EVCertificateHandler) error {
	return csms.Handle(profile.router, csms.TypedHandler[v201.Get15118EVCertificateRequest, v201.Get15118EVCertificateConfirmation](handler))
}

func (profile *Profile) HandleGetCertificateStatus(handler GetCertificateStatusHandler) error {
	return csms.Handle(profile.router, csms.TypedHandler[v201.GetCertificateStatusRequest, v201.GetCertificateStatusConfirmation](handler))
}

func (profile *Profile) HandleLogStatusNotification(handler LogStatusNotificationHandler) error {
	return csms.Handle(profile.router, csms.TypedHandler[v201.LogStatusNotificationRequest, v201.LogStatusNotificationConfirmation](handler))
}

func (profile *Profile) HandleNotifyChargingLimit(handler NotifyChargingLimitHandler) error {
	return csms.Handle(profile.router, csms.TypedHandler[v201.NotifyChargingLimitRequest, v201.NotifyChargingLimitConfirmation](handler))
}

func (profile *Profile) HandleNotifyEVChargingNeeds(handler NotifyEVChargingNeedsHandler) error {
	return csms.Handle(profile.router, csms.TypedHandler[v201.NotifyEVChargingNeedsRequest, v201.NotifyEVChargingNeedsConfirmation](handler))
}

func (profile *Profile) HandleNotifyEVChargingSchedule(handler NotifyEVChargingScheduleHandler) error {
	return csms.Handle(profile.router, csms.TypedHandler[v201.NotifyEVChargingScheduleRequest, v201.NotifyEVChargingScheduleConfirmation](handler))
}

func (profile *Profile) HandlePublishFirmwareStatusNotification(handler PublishFirmwareStatusNotificationHandler) error {
	return csms.Handle(profile.router, csms.TypedHandler[v201.PublishFirmwareStatusNotificationRequest, v201.PublishFirmwareStatusNotificationConfirmation](handler))
}

func (profile *Profile) HandleReportChargingProfiles(handler ReportChargingProfilesHandler) error {
	return csms.Handle(profile.router, csms.TypedHandler[v201.ReportChargingProfilesRequest, v201.ReportChargingProfilesConfirmation](handler))
}

func (profile *Profile) HandleSecurityEventNotification(handler SecurityEventNotificationHandler) error {
	return csms.Handle(profile.router, csms.TypedHandler[v201.SecurityEventNotificationRequest, v201.SecurityEventNotificationConfirmation](handler))
}

func (profile *Profile) HandleSignCertificate(handler SignCertificateHandler) error {
	return csms.Handle(profile.router, csms.TypedHandler[v201.SignCertificateRequest, v201.SignCertificateConfirmation](handler))
}

func (profile *Profile) CallCertificateSigned(ctx context.Context, session *csms.Session, request v201.CertificateSignedRequest) (v201.CertificateSignedConfirmation, error) {
	return callBooted[v201.CertificateSignedRequest, v201.CertificateSignedConfirmation](profile, ctx, session, request)
}

func (profile *Profile) CallChangeAvailability(ctx context.Context, session *csms.Session, request v201.ChangeAvailabilityRequest) (v201.ChangeAvailabilityConfirmation, error) {
	return callBooted[v201.ChangeAvailabilityRequest, v201.ChangeAvailabilityConfirmation](profile, ctx, session, request)
}

func (profile *Profile) CallClearChargingProfile(ctx context.Context, session *csms.Session, request v201.ClearChargingProfileRequest) (v201.ClearChargingProfileConfirmation, error) {
	return callBooted[v201.ClearChargingProfileRequest, v201.ClearChargingProfileConfirmation](profile, ctx, session, request)
}

func (profile *Profile) CallCostUpdated(ctx context.Context, session *csms.Session, request v201.CostUpdatedRequest) (v201.CostUpdatedConfirmation, error) {
	return callBooted[v201.CostUpdatedRequest, v201.CostUpdatedConfirmation](profile, ctx, session, request)
}

func (profile *Profile) CallDataTransfer(ctx context.Context, session *csms.Session, request v201.DataTransferRequest) (v201.DataTransferConfirmation, error) {
	return callBooted[v201.DataTransferRequest, v201.DataTransferConfirmation](profile, ctx, session, request)
}

func (profile *Profile) CallDeleteCertificate(ctx context.Context, session *csms.Session, request v201.DeleteCertificateRequest) (v201.DeleteCertificateConfirmation, error) {
	return callBooted[v201.DeleteCertificateRequest, v201.DeleteCertificateConfirmation](profile, ctx, session, request)
}

func (profile *Profile) CallGetChargingProfiles(ctx context.Context, session *csms.Session, request v201.GetChargingProfilesRequest) (v201.GetChargingProfilesConfirmation, error) {
	return callBooted[v201.GetChargingProfilesRequest, v201.GetChargingProfilesConfirmation](profile, ctx, session, request)
}

func (profile *Profile) CallGetInstalledCertificateIds(ctx context.Context, session *csms.Session, request v201.GetInstalledCertificateIdsRequest) (v201.GetInstalledCertificateIdsConfirmation, error) {
	return callBooted[v201.GetInstalledCertificateIdsRequest, v201.GetInstalledCertificateIdsConfirmation](profile, ctx, session, request)
}

func (profile *Profile) CallGetLog(ctx context.Context, session *csms.Session, request v201.GetLogRequest) (v201.GetLogConfirmation, error) {
	return callBooted[v201.GetLogRequest, v201.GetLogConfirmation](profile, ctx, session, request)
}

func (profile *Profile) CallInstallCertificate(ctx context.Context, session *csms.Session, request v201.InstallCertificateRequest) (v201.InstallCertificateConfirmation, error) {
	return callBooted[v201.InstallCertificateRequest, v201.InstallCertificateConfirmation](profile, ctx, session, request)
}

func (profile *Profile) CallPublishFirmware(ctx context.Context, session *csms.Session, request v201.PublishFirmwareRequest) (v201.PublishFirmwareConfirmation, error) {
	return callBooted[v201.PublishFirmwareRequest, v201.PublishFirmwareConfirmation](profile, ctx, session, request)
}

func (profile *Profile) CallSetChargingProfile(ctx context.Context, session *csms.Session, request v201.SetChargingProfileRequest) (v201.SetChargingProfileConfirmation, error) {
	return callBooted[v201.SetChargingProfileRequest, v201.SetChargingProfileConfirmation](profile, ctx, session, request)
}

func (profile *Profile) CallUnlockConnector(ctx context.Context, session *csms.Session, request v201.UnlockConnectorRequest) (v201.UnlockConnectorConfirmation, error) {
	return callBooted[v201.UnlockConnectorRequest, v201.UnlockConnectorConfirmation](profile, ctx, session, request)
}

func (profile *Profile) CallUnpublishFirmware(ctx context.Context, session *csms.Session, request v201.UnpublishFirmwareRequest) (v201.UnpublishFirmwareConfirmation, error) {
	return callBooted[v201.UnpublishFirmwareRequest, v201.UnpublishFirmwareConfirmation](profile, ctx, session, request)
}

func (profile *Profile) CallUpdateFirmware(ctx context.Context, session *csms.Session, request v201.UpdateFirmwareRequest) (v201.UpdateFirmwareConfirmation, error) {
	return callBooted[v201.UpdateFirmwareRequest, v201.UpdateFirmwareConfirmation](profile, ctx, session, request)
}
