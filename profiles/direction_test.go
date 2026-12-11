package profiles_test

import (
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/seanlee0923/ocpp/profiles/ocpp16"
	"github.com/seanlee0923/ocpp/profiles/ocpp201"
	"github.com/seanlee0923/ocpp/profiles/ocpp21"
)

// This inventory follows the request initiator defined by the official OCA
// specifications. Handle means Charging Station -> CSMS; Call means CSMS ->
// Charging Station. Keeping the complete public wrapper set here makes a
// direction change or an accidentally added wrapper fail review visibly.
func TestProfileWrapperDirections(t *testing.T) {
	tests := []struct {
		name     string
		profile  any
		inbound  []string
		after    []string
		outbound []string
	}{
		{
			name: "OCPP 1.6", profile: (*ocpp16.Profile)(nil),
			inbound: []string{
				"FirmwareStatusNotification",
				"Authorize", "BootNotification", "DataTransfer", "Heartbeat", "LogStatusNotification", "MeterValues",
				"SecurityEventNotification", "SignCertificate", "SignedFirmwareStatusNotification", "StartTransaction",
				"StatusNotification", "StopTransaction",
			},
			after: []string{"BootNotification"},
			outbound: []string{
				"ClearChargingProfile", "SetChargingProfile", "UpdateFirmware",
				"CertificateSigned", "ChangeAvailability", "ChangeConfiguration", "DataTransfer", "DeleteCertificate",
				"ExtendedTriggerMessage", "GetConfiguration", "GetInstalledCertificateIds", "GetLog", "InstallCertificate",
				"RemoteStartTransaction", "RemoteStopTransaction", "Reset", "SignedUpdateFirmware", "TriggerMessage",
				"UnlockConnector",
			},
		},
		{
			name: "OCPP 2.0.1", profile: (*ocpp201.Profile)(nil),
			inbound: []string{
				"ClearedChargingLimit", "DataTransfer", "FirmwareStatusNotification", "Get15118EVCertificate", "GetCertificateStatus", "LogStatusNotification", "NotifyChargingLimit", "NotifyEVChargingNeeds", "NotifyEVChargingSchedule", "PublishFirmwareStatusNotification", "ReportChargingProfiles", "SecurityEventNotification", "SignCertificate", "Authorize", "BootNotification", "Heartbeat", "MeterValues", "NotifyReport", "StatusNotification", "TransactionEvent"},
			after: []string{"BootNotification"},
			outbound: []string{
				"CertificateSigned", "ChangeAvailability", "ClearChargingProfile", "CostUpdated", "DataTransfer", "DeleteCertificate", "GetChargingProfiles", "GetInstalledCertificateIds", "GetLog", "InstallCertificate", "PublishFirmware", "SetChargingProfile", "UnlockConnector", "UnpublishFirmware", "UpdateFirmware", "GetBaseReport", "GetReport", "GetVariables", "RequestStartTransaction", "RequestStopTransaction", "Reset", "SetVariables", "TriggerMessage"},
		},
		{
			name: "OCPP 2.1", profile: (*ocpp21.Profile)(nil),
			inbound: []string{
				"DataTransfer", "LogStatusNotification", "SecurityEventNotification",
				"Authorize", "BatterySwap", "BootNotification", "ClearedChargingLimit", "ClosePeriodicEventStream",
				"FirmwareStatusNotification", "Get15118EVCertificate", "GetCertificateChainStatus", "GetCertificateStatus", "Heartbeat",
				"MeterValues", "NotifyChargingLimit", "NotifyDERAlarm", "NotifyDERStartStop", "NotifyEVChargingNeeds",
				"NotifyEVChargingSchedule", "NotifyPeriodicEventStream", "NotifyPriorityCharging", "NotifyReport", "NotifySettlement",
				"OpenPeriodicEventStream", "PublishFirmwareStatusNotification", "PullDynamicScheduleUpdate", "ReportChargingProfiles",
				"ReportDERControl", "SignCertificate", "StatusNotification", "TransactionEvent", "VatNumberValidation",
			},
			after: []string{"BootNotification"},
			outbound: []string{
				"ChangeAvailability", "DataTransfer", "GetLog", "UnlockConnector",
				"AFRRSignal", "AdjustPeriodicEventStream", "CertificateSigned", "ChangeTransactionTariff", "ClearChargingProfile",
				"ClearDERControl", "ClearTariffs", "CostUpdated", "DeleteCertificate", "GetBaseReport", "GetChargingProfiles",
				"GetDERControl", "GetInstalledCertificateIds", "GetPeriodicEventStream", "GetReport", "GetTariffs", "GetVariables", "TriggerMessage",
				"InstallCertificate", "NotifyAllowedEnergyTransfer", "NotifyWebPaymentStarted", "PublishFirmware", "RequestBatterySwap",
				"RequestStartTransaction", "RequestStopTransaction", "Reset", "SetChargingProfile", "SetDefaultTariff", "SetDERControl",
				"SetVariables", "UnpublishFirmware", "UpdateDynamicSchedule", "UpdateFirmware", "UsePriorityCharging",
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			gotInbound, gotAfter, gotOutbound := wrapperNames(reflect.TypeOf(test.profile))
			assertNames(t, "inbound Handle wrappers", gotInbound, test.inbound)
			assertNames(t, "post-response HandleAfter wrappers", gotAfter, test.after)
			assertNames(t, "outbound Call wrappers", gotOutbound, test.outbound)
		})
	}
}

func wrapperNames(profile reflect.Type) (inbound, after, outbound []string) {
	for i := 0; i < profile.NumMethod(); i++ {
		name := profile.Method(i).Name
		switch {
		case strings.HasPrefix(name, "Handle") && strings.HasSuffix(name, "After"):
			after = append(after, strings.TrimSuffix(strings.TrimPrefix(name, "Handle"), "After"))
		case strings.HasPrefix(name, "Handle"):
			inbound = append(inbound, strings.TrimPrefix(name, "Handle"))
		case strings.HasPrefix(name, "Call"):
			outbound = append(outbound, strings.TrimPrefix(name, "Call"))
		}
	}
	return inbound, after, outbound
}

func assertNames(t *testing.T, label string, got, want []string) {
	t.Helper()
	sort.Strings(got)
	sort.Strings(want)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%s:\n got: %v\nwant: %v", label, got, want)
	}
}
