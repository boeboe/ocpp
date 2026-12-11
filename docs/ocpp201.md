# OCPP 2.0.1

**한국어** | [English](en/ocpp201.md)

WebSocket subprotocol은 `ocpp2.0.1`이며 생성 타입은 Edition 4 Schema를 기준으로 한다.

## Core Profile

`profiles/ocpp201`은 Boot 등록 상태와 Core typed API를 제공한다.

```go
profile, err := ocpp201.NewProfile(router)
if err != nil {
    return err
}

err = profile.HandleBootNotification(func(
    ctx context.Context,
    session *csms.Session,
    request v201.BootNotificationRequest,
) (v201.BootNotificationConfirmation, error) {
    return v201.BootNotificationConfirmation{
        CurrentTime: time.Now().UTC().Format(time.RFC3339),
        Interval:    300,
        Status:      v201.BootNotificationConfirmationRegistrationStatusEnumAccepted,
    }, nil
})
```

| 영역 | 충전기 → CSMS (`Handle…`) | CSMS → 충전기 (`Call…`) |
|---|---|---|
| 등록·상태 | `BootNotification`, `Heartbeat`, `StatusNotification` | `Reset`, `ChangeAvailability`, `UnlockConnector`, `TriggerMessage` |
| 인증·거래 | `Authorize`, `TransactionEvent`, `MeterValues` | `RequestStartTransaction`, `RequestStopTransaction`, `CostUpdated` |
| 설정·보고 | `NotifyReport` | `GetVariables`, `SetVariables`, `GetBaseReport`, `GetReport` |
| Smart charging | `NotifyEVChargingNeeds`, `NotifyEVChargingSchedule`, `NotifyChargingLimit`, `ClearedChargingLimit`, `ReportChargingProfiles` | `SetChargingProfile`, `GetChargingProfiles`, `ClearChargingProfile` |
| 인증서·보안 | `SignCertificate`, `Get15118EVCertificate`, `GetCertificateStatus`, `SecurityEventNotification` | `CertificateSigned`, `InstallCertificate`, `DeleteCertificate`, `GetInstalledCertificateIds` |
| Firmware·로그 | `FirmwareStatusNotification`, `PublishFirmwareStatusNotification`, `LogStatusNotification` | `UpdateFirmware`, `PublishFirmware`, `UnpublishFirmware`, `GetLog` |
| 기타 | `DataTransfer` | `DataTransfer` |

`HandleBootNotificationAfter`는 BootNotification 응답을 보낸 뒤에 실행할 작업을 등록한다.

wrapper가 없는 Action(monitoring, display, reservation, local authorization list 등)도
생성 타입과 `csms.Handle`, `csms.Call`로 사용할 수 있다.

등록 상태 처리는 1.6과 같다([Boot 등록 상태와 재연결](registration.md)). `Pending`/`Rejected`
세션의 outbound call은 `ocpp201.ErrNotBooted`를 반환한다.

## 애플리케이션의 몫

2.0.1에서는 1.6의 Start/StopTransaction 대신 TransactionEvent가 transaction lifecycle의
중심이다. transactionId, seqNo, eventType의 업무 일관성과 영속화는 애플리케이션 책임이다.
