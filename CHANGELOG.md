# Changelog

**한국어** | [English](CHANGELOG.en.md)

이 프로젝트는 [Keep a Changelog](https://keepachangelog.com/ko/1.1.0/) 형식과
[시맨틱 버저닝](https://semver.org/lang/ko/)을 따릅니다. `v0.x`에서는 release
note를 통한 API 변경을 허용하며, `v1`부터 같은 major 내 source compatibility를
유지합니다.

## [Unreleased]

## [0.9.1] - 2026-12-14

v0.9.0에서 올릴 때 코드 수정은 필요 없습니다.

### Fixed

- 세션을 교체할 때, 이미 도착 중인 응답을 버리고 대기 중인 `Call`을 `ErrSessionReplaced`로
  실패시키던 문제. 대기 중인 `Call`이 있으면 기존 연결을 최대 3초 더 열어 응답만 받는다.
  ([#42](https://github.com/seanlee0923/ocpp/issues/42))

## [0.9.0] - 2026-12-14

`station`에 로깅·메트릭이 생기고 profile wrapper가 버전 간에 맞춰진 릴리스입니다.
**v0.8에서 코드 수정 없이 올릴 수 있습니다.**

### Added

- `station.Config`에 `Logger`와 `Metrics` 추가. 로그·메트릭 타입은 `protocol`로 옮겼고
  `csms`의 이름은 alias로 남아 기존 코드는 그대로 동작한다. 접속 실패용
  `LogSessionConnectFailed`, `MetricSessionConnectFailed`가 새로 생겼다.
  ([#38](https://github.com/seanlee0923/ocpp/issues/38))
- profile wrapper를 버전 간에 맞췄다. 한 버전에서 wrapper가 있는 Action은 그 Action이
  있는 모든 버전에 있다. ([#37](https://github.com/seanlee0923/ocpp/issues/37))
  - `ocpp201`: `DataTransfer`, smart charging, 인증서, firmware, 로그 관련 `Handle` 13개와
    `Call` 15개
  - `ocpp21`: `DataTransfer`, `LogStatusNotification`, `SecurityEventNotification` handler와
    `CallChangeAvailability`, `CallDataTransfer`, `CallGetLog`, `CallUnlockConnector`
  - `ocpp16`: `HandleFirmwareStatusNotification`, `CallSetChargingProfile`,
    `CallClearChargingProfile`, `CallUpdateFirmware`
  - `ocpp201`, `ocpp21`에 `HandleBootNotificationAfter`
- 숫자 기반 타입에 `String` 추가: `csms.SessionState`, `MetricEventType`, `LogLevel`,
  `SecurityProfile`, `DuplicateSessionDecision`, `protocol.MessageTypeID`,
  `PayloadDirection`, 각 profile의 `RegistrationState`. `%v`로 출력하면 숫자 대신 이름이
  나온다. ([#36](https://github.com/seanlee0923/ocpp/issues/36))

### Fixed

- profile: `Pending` 상태의 충전기에 `GetLog`, `UpdateFirmware`, `SignedUpdateFirmware`,
  `PublishFirmware`, `GetChargingProfiles`, `GetDERControl`을 요청하면 충전기가 이어서 보내는
  보고를 `SecurityError`로 거절하던 문제. ([#41](https://github.com/seanlee0923/ocpp/issues/41))
- `csms.Server.SessionCount`가 개수를 세려고 모든 세션의 목록을 만들던 것을 카운터로
  바꿨다. 비용이 접속 수에 비례하지 않는다.
  ([#39](https://github.com/seanlee0923/ocpp/issues/39))
- 세션 교체를 준비하는 동안 기존 연결이 끊기고 새 연결이 upgrade에 실패하면, 끊긴 세션이
  `Sessions`, `Session`, `SessionCount`에 계속 남던 문제.
  ([#40](https://github.com/seanlee0923/ocpp/issues/40))

## [0.8.0] - 2026-12-11

v1.0.0을 앞두고 공개 API를 정리한 릴리스입니다. **v0.7에서 올릴 때는 아래 "Changed"를
확인하세요.** `csms.Middleware`와 `protocol.CallError.Code`의 타입이 바뀌었고, `station`의
keepalive가 기본으로 켜집니다.

### Added

- `station.ErrInvalidConfiguration` — `New`, `SetURL`, `SetKeepalive`의 설정 오류를
  `errors.Is`로 구분할 수 있다. ([#29](https://github.com/seanlee0923/ocpp/issues/29))
- `station.HandshakeError` — CSMS가 접속을 거절하면 HTTP 상태 코드(예: 401)와 header를
  알 수 있다.
- `station.Config.OnConnectError` — 접속 시도가 실패할 때마다 호출된다. `ReconnectPolicy`를
  쓰면 실패가 보고되지 않던 문제를 해결한다.
  ([#27](https://github.com/seanlee0923/ocpp/issues/27))

### Fixed

- OCPP 2.0.1/2.1에서 알 수 없는 메시지 타입에 `MessageTypeNotSupported` CALLERROR로
  응답하던 것을 응답 없이 무시하도록 수정. OCPP-J errata가 이 에러 코드를 폐기했다.
  `protocol.MessageTypeNotSupported`는 deprecated다.
  ([#35](https://github.com/seanlee0923/ocpp/issues/35))
- TCP 연결이 맺어지는 순간이나 맺는 중에 `Stop`(또는 context 취소)하면 `Run`이
  `HandshakeTimeout`(기본 10초)까지 반환하지 않던 문제 수정.
  ([#31](https://github.com/seanlee0923/ocpp/issues/31))

### Changed

- **동작 변경:** `station`의 keepalive가 기본으로 켜진다. `csms`와 같이 30초마다 ping을
  보내고 90초 동안 조용하면 연결을 끊는다. `PingInterval`, `PongTimeout`, `SetKeepalive`에서
  0은 기본값, 음수는 끄기다(전에는 0이 끄기였고 음수는 에러). 기존처럼 끄려면 둘 다 `-1`로
  설정한다. `PongTimeout`만 30초 이하로 두었거나 `PingInterval`만 90초 이상으로 둔 설정은
  이제 에러가 된다. ([#34](https://github.com/seanlee0923/ocpp/issues/34))
- **호환성 변경:** `csms.Middleware`가 `func(protocol.Version, string, Handler) Handler`에서
  `func(csms.Route, Handler) Handler`가 됐다. `Route`에는 `Version`, `Action`,
  `MessageType`(CALL 또는 SEND)이 있다. ([#32](https://github.com/seanlee0923/ocpp/issues/32))
- **호환성 변경:** `protocol.CallError.Code`와 `CallResultError.Code`가 `string`에서
  `protocol.ErrorCode`가 됐다. 문자열 리터럴은 그대로 컴파일되고, `string` 변수를 넣던
  코드는 `protocol.ErrorCode(...)` 변환이 필요하다.
  ([#33](https://github.com/seanlee0923/ocpp/issues/33))
- `station.New`가 `SetURL`처럼 URL을 검사한다. `ws://`/`wss://`가 아니거나 계정 정보,
  query, fragment가 있으면 접속을 시도하기 전에 에러를 반환한다.
  ([#28](https://github.com/seanlee0923/ocpp/issues/28))

## [0.7.1] - 2026-12-11

### Fixed

- `station.Handle`이 스키마에 맞지 않는 요청에 항상 `InternalError`로 응답하던 문제 수정.
  `csms.Handle`처럼 `TypeConstraintViolation`, `OccurrenceConstraintViolation`,
  `PropertyConstraintViolation`, `FormatViolation`(1.6은 해당 철자의 코드)으로 알린다.
  ([#25](https://github.com/seanlee0923/ocpp/issues/25))
- `station`의 `OnDisconnect`가 `Stop`이나 context 취소 때 `use of closed network
  connection` 같은 읽기 에러를 받던 문제 수정. 이제 `ErrStopped`, `ctx.Err()`를 받는다.
  ([#26](https://github.com/seanlee0923/ocpp/issues/26))

## [0.7.0] - 2026-12-11

### Added

- OCPP 1.6 Security Whitepaper(edition 4)의 메시지 11종을 `v16`에 추가: `CertificateSigned`,
  `DeleteCertificate`, `ExtendedTriggerMessage`, `GetInstalledCertificateIds`, `GetLog`,
  `InstallCertificate`, `LogStatusNotification`, `SecurityEventNotification`,
  `SignCertificate`, `SignedFirmwareStatusNotification`, `SignedUpdateFirmware`.
- `profiles/ocpp16`에 위 메시지의 `Handle...`/`Call...` 메서드 추가.
  `CallExtendedTriggerMessage`로 요청한 메시지는 `Pending` 상태에서도 받는다.
  ([#16](https://github.com/seanlee0923/ocpp/issues/16))

## [0.6.1] - 2026-12-11

### Fixed

- 표준 라이브러리 취약점 2건(`net/http`; `GO-2026-7051`, `GO-2026-7052`)을 반영해 Go
  1.26.12로 툴체인 상향. 라이브러리를 쓰는 쪽도 1.26.12 이상을 권장한다.
- `station`이 `Stop`, `Reconnect`, context 취소 때 WebSocket close frame 없이 연결을 끊어
  CSMS에 비정상 종료(1006)로 기록되던 문제 수정. 이제 1000을, 잘못된 메시지 때문에 끊을
  때는 1002를 보낸다. ([#24](https://github.com/seanlee0923/ocpp/issues/24))

## [0.6.0] - 2026-12-10

### Added

- 각 profile에 `AllowAllWhilePending` 추가 — `Pending` 상태의 inbound 메시지를 모두 받는다.
- OCPP 2.0.1/2.1 profile에 `CallTriggerMessage`, `CallGetReport` 추가.
- `station.Station.Reset` 추가 — `Stop`한 station을 다시 `Run`할 수 있게 한다. 등록한
  핸들러는 유지된다.
- `station.Station.Reconnect`, `SetURL`, `SetBasicAuth`, `SetTLSConfig`, `SetKeepalive` 추가 —
  객체를 새로 만들지 않고 서버 주소, 비밀번호, TLS, keepalive를 바꾼다.
- `station.ErrAlreadyRunning`, `station.ErrReconnectRequested` 추가.
  ([#17](https://github.com/seanlee0923/ocpp/issues/17))

### Fixed

- profile이 `Pending` 상태에서 CSMS의 모든 call을 `ErrNotBooted`로 막고, CSMS가 요청한
  메시지까지 거부하던 문제 수정. 스펙대로 설정 조회·변경 등은 보낼 수 있고(원격
  시작·정지만 불가), `TriggerMessage`/`GetBaseReport`/`GetReport`로 요청한 메시지를
  받는다. ([#23](https://github.com/seanlee0923/ocpp/issues/23))
- 접속 중에 `Stop`이나 context 취소가 일어나면 `ReconnectPolicy`가 없을 때 `Run`이
  `ErrStopped`나 context 에러 대신 소켓 에러를 반환하던 문제 수정.

### Changed

- OCPP 2.0.1/2.1 profile이 등록되지 않은 충전소의 메시지를 거부할 때 `ProtocolError`
  대신 스펙이 정한 `SecurityError`를 보낸다. 1.6은 그대로다.

## [0.5.1] - 2026-12-10

### Fixed

- 쓰기 timeout이 한 번 나면 그 연결로 아무것도 보낼 수 없게 되는데도 연결이 열려 있던
  문제 수정(`csms`, `station`). 느린 `OnFrame`이나 차례를 기다린 `Call` 때문에 deadline이
  지난 경우에는 이제 쓰지 않고 `context.DeadlineExceeded`를 반환하며, 쓰기가 실제로
  실패하면 연결을 닫아 재접속하게 한다.
  ([#18](https://github.com/seanlee0923/ocpp/issues/18))
- 연결이 끊긴 뒤에도 슬롯을 기다리던 inbound 메시지의 handler가 실행될 수 있던 문제
  수정(`csms`, `station`). `MaxConcurrentHandlers: 1`에서 0.5.0부터 자주 발생했다.
  ([#19](https://github.com/seanlee0923/ocpp/issues/19))
- `CallError.Details`에 `[]byte`를 넣으면 base64 문자열로 인코딩돼 빈 객체가 전송되던
  문제 수정. JSON으로 취급한다. ([#20](https://github.com/seanlee0923/ocpp/issues/20))
- `PongTimeout`을 끄면 `SessionInfo.LastPongAt`이 갱신되지 않던 문제 수정.
  ([#21](https://github.com/seanlee0923/ocpp/issues/21))
- 메시지가 동시에 도착하면 registration restorer가 한 세션에 여러 번 호출되던 문제
  수정. ([#22](https://github.com/seanlee0923/ocpp/issues/22))

## [0.5.0] - 2026-12-10

### Added

- `csms.Config.FallbackVersion` 추가 — WebSocket 서브프로토콜을 보내지 않는 충전소의
  OCPP 버전을 애플리케이션이 정해 받을 수 있다. 설정하지 않으면 이전처럼 거부한다.
  ([#14](https://github.com/seanlee0923/ocpp/issues/14))
- `csms.Config.IgnoreInvalidMessages`, `station.Config.IgnoreInvalidMessages` 추가 —
  유효한 OCPP-J가 아닌 메시지를 받아도 그 메시지만 버리고 연결을 유지한다.
  ([#15](https://github.com/seanlee0923/ocpp/issues/15))
- `csms.Config.OnFrame`, `station.Config.OnFrame`, `protocol.Frame` 추가 — 송수신하는
  모든 메시지의 원문을 관찰한다. 파싱에 실패한 수신 메시지도 포함된다.
  ([#12](https://github.com/seanlee0923/ocpp/issues/12))
- `csms.Config.PingInterval`과 `PongTimeout`에 음수를 주면 해당 기능을 끈다. 이전에는
  끌 방법이 없었다. ([#10](https://github.com/seanlee0923/ocpp/issues/10))
- `csms.Config.AllowConcurrentCalls`, `station.Config.AllowConcurrentCalls` 추가 —
  CALL을 동시에 보내던 이전 동작을 선택한다.
- 각 profile에 `SetRegistrationRestorer` 추가 — BootNotification을 보내지 않은 세션의
  등록 상태를 애플리케이션이 알려줄 수 있다.
- OCPP 2.1 `CALLRESULTERROR`(MessageType 5) 지원 — `protocol.CallResultError`,
  `csms.Config.OnCallResultError`, `station.Config.OnCallResultError`. 지금까지는
  `MessageTypeNotSupported`로 응답했다.
- `protocol.DecodeVersion` 추가 — 협상한 버전에 없는 MessageType을
  `*UnsupportedMessageTypeError`로 보고한다.
- `station.ReconnectPolicy.RandomRange` 추가 — 재연결 지연에 임의 시간을 더한다.

### Fixed

- `MaxConcurrentHandlers: 1`이어도 inbound 메시지가 도착 순서와 다르게 처리되던 문제
  수정. 1이면 이제 도착한 순서대로 하나씩 처리한다(`csms`, `station`).
  ([#13](https://github.com/seanlee0923/ocpp/issues/13))
- `csms` 핸들러가 `CallError.Details`에 객체가 아닌 값(문자열, 배열 등)을 넣으면
  CALLERROR가 인코딩되지 않아 CALL에 응답이 없던 문제 수정. 빈 객체로 보낸다.
- profile이 재연결한 충전기의 모든 메시지를 `ProtocolError`로 거부하던 문제 수정.
  OCPP-J는 재연결 시 BootNotification을 다시 보내지 말라고 하는데, 등록 상태가 세션에만
  있어 CSMS 재시작이나 네트워크 순단 뒤 규정을 지키는 충전기가 동작하지 못했다.
  ([#3](https://github.com/seanlee0923/ocpp/issues/3))
- `csms`가 pong만으로 생존을 판정해, 메시지나 ping을 계속 보내지만 pong을 보내지 않는
  충전기를 `ErrPongTimeout`으로 끊던 문제 수정. 이제 `station`과 같이 모든 수신 frame이
  `PongTimeout`을 갱신한다.
  ([#4](https://github.com/seanlee0923/ocpp/issues/4))
- 알 수 없는 MessageType을 받으면 OCPP 1.6 연결을 끊던 문제 수정. OCPP-J 규정대로
  무시한다. 1.6에서 받은 SEND도 같다.
  ([#5](https://github.com/seanlee0923/ocpp/issues/5))
- `&station.ReconnectPolicy{}`처럼 `InitialDelay`가 0이면 지연 없이 재접속을 반복하던
  문제 수정.
  ([#6](https://github.com/seanlee0923/ocpp/issues/6))

### Changed

- `csms`와 `station`의 CALLERROR 타입을 `protocol`의 공통 타입으로 통일했다:
  `protocol.ErrorCode`, `protocol.HandlerError`(`CallError`), `protocol.RemoteError`
  (`RemoteCallError`). 두 패키지의 이름은 alias라 `errors.As` 한 번으로 어느 쪽 에러든
  잡힌다. `csms`를 쓰는 코드는 그대로 컴파일된다. `station`에서는 `Code`가 `string`에서
  `ErrorCode`로 바뀌어 `string` 변수를 넣던 코드는 `protocol.ErrorCode(code)` 변환이
  필요하고, `CallError.Details`는 `json.RawMessage`에서 `any`가 됐다.
  `station.RemoteCallError`의 에러 문자열은 `OCPP CALLERROR ...`로 바뀌었다.
  ([#9](https://github.com/seanlee0923/ocpp/issues/9))
- `go.mod`의 최소 Go 버전을 1.26.11에서 1.26.0으로 낮추고 `toolchain go1.26.11`로
  분리했다. 라이브러리를 쓰는 쪽이 특정 패치 버전을 강제받지 않는다. 표준 라이브러리
  보안 수정은 사용하는 쪽의 toolchain에 달려 있으므로 1.26.11 이상을 권장한다.
  ([#11](https://github.com/seanlee0923/ocpp/issues/11))
- `csms.Call`과 `station.Call`은 연결당 CALL을 하나씩 보낸다. OCPP-J는 앞의 CALL이
  응답을 받거나 timeout되기 전에 다음 CALL을 보내지 말라고 한다(2.0.1/2.1은 SHALL NOT).
  뒤의 호출은 차례를 기다리며 그 시간도 context deadline에 포함된다.
  ([#7](https://github.com/seanlee0923/ocpp/issues/7))
- profile은 이제 BootNotification에 `Pending`이나 `Rejected`로 답한 세션만 차단한다.
  BootNotification을 아직 보내지 않은 세션은 통과한다. 이전처럼 막으려면
  `SetRegistrationRestorer`에서 `RegistrationRejected`를 반환한다.
- `station.ReconnectPolicy`의 0 값 필드가 기본값을 선택한다: `InitialDelay` 1초,
  `MaxDelay` 60초(이전: 상한 없음), `Multiplier` 2(이전: 1), `RandomRange`는
  `InitialDelay`.
- `station.Config`의 0 값이 `csms`와 같은 기본값을 선택한다: `CallTimeout` 30초,
  `MaxPendingCalls` 100, `HandshakeTimeout` 10초. 이전에는 셋 다 무제한이어서
  deadline 없는 `station.Call`이 영원히 반환하지 않을 수 있었다.
  ([#8](https://github.com/seanlee0923/ocpp/issues/8))

## [0.4.0] - 2026-12-01

### Added

- `protocol.DecodePayload[T]` 추가 — router middleware나 raw `Handler`처럼 원본
  payload를 받는 곳에서 typed handler와 같은 스키마 검증과 디코딩(소수부가 0인
  정수 포함)을 수행한다. 지금까지는 생성 타입에 직접 `json.Unmarshal`해야 해서
  스키마 검증을 건너뛰었고 소수부가 0인 정수에서 실패했다.

### Fixed

- 소수부가 0인 정수(`20000.0`, `2e4` 등)를 `csms`가 `FormatViolation`으로 거부하던
  문제 수정([#2](https://github.com/seanlee0923/ocpp/issues/2)). OCPP 2.x 스키마는
  JSON Schema draft-06이라 이런 값도 `integer`이고 스키마 검증도 통과시켰지만, 생성
  타입의 `int` 필드로 디코딩하는 `encoding/json`이 정수 표기만 받아 검증과 디코딩이
  어긋났다. 이제 `csms.Handle`/`HandleSend`/`HandleAfter`/`Call`과
  `station.Handle`/`Call`이 이런 값을 `int`로 디코딩한다. 정상 표기 payload는 기존과
  같은 경로로 처리되어 추가 비용이 없고, 생성 타입과 공개 API는 바뀌지 않는다.
  OCPP 1.6 payload에도 같은 규칙을 적용한다.
- 표준 라이브러리 취약점 11건(`net/http`, `crypto/tls`, `crypto/x509`,
  `net/textproto`, `encoding/asn1`; `GO-2026-6859` 등)을 반영해 Go 1.26.11로
  툴체인 상향

## [0.3.0] - 2026-08-13

### Added

- `station.Config`에 `PingInterval`/`PongTimeout` 추가 — 지금까지 keepalive
  설정은 `csms` 쪽에만 있었고 `station`은 read deadline조차 설정하지 않아,
  ping을 보내지 않는 CSMS나 조용히 죽은(half-open) CSMS를 클라이언트가 감지할
  방법이 없었다. `PingInterval`은 station이 직접 WebSocket ping을 보내게 하고,
  `PongTimeout`은 CSMS가 그동안 아무 frame도 보내지 않으면 연결을 새 sentinel
  `station.ErrPongTimeout`으로 끊어 기존 `ReconnectPolicy`에 태운다. 둘 다
  기본값 0(비활성)이라 기존 동작은 그대로이며, 함께 설정하면
  `PongTimeout > PingInterval`을 요구한다(`csms`의 동일 검사와 대칭).
  `PongTimeout`은 pong뿐 아니라 OCPP 메시지와 CSMS가 보낸 ping으로도 갱신되므로
  "CSMS가 조용해졌다"를 측정하며, 그 덕에 `PingInterval` 없이 단독으로도 쓸 수
  있다(`csms`의 pong 전용 갱신과 의도적으로 다른 점). WebSocket ping은 OCPP
  Heartbeat이 아니므로 CSMS의 OCPP 레벨 idle timeout(`csms.Config.IdleTimeout`
  포함 — pong을 활동으로 세지 않는다)을 만족시키지 못한다는 점을 README와
  sessions 문서 한/영에 명시했다.

### Fixed

- `csms.Call`/`station.Call`이 ctx deadline 만료로 실패한 write를 raw net
  error(`writev tcp ...: i/o timeout`)로 반환하던 문제 수정. ctx의 deadline이
  `WriteTimeout`보다 이르면 그 deadline이 그대로 socket write deadline이 되므로,
  write 도중 만료는 사실상 호출자의 deadline 만료인데도
  `errors.Is(err, context.DeadlineExceeded)`가 false였다. outbound call metric은
  이미 `classifyContextOutcome(callCtx.Err())`로 판단해 `MetricOutboundCallTimeout`을
  내보내고 있어 같은 사건을 에러와 metric이 서로 다르게 보고했다. 이제 write 실패 시
  ctx가 종료된 상태면 ctx의 error로 감싸 반환하며 transport 상세는 메시지에 남긴다.
  단순히 `ctx.Err()`만 보는 것으로는 부족한데, socket deadline과 ctx timer가 같은
  시각에 예약되어 socket이 수 마이크로초 차이로 먼저 발화하는 경우 `ctx.Err()`가 아직
  nil이기 때문이다 — 그래서 적용된 deadline의 출처를 함께 추적한다. 이 불일치는
  실제로 CI를 간헐적으로 깨뜨리고 있었다(`TestOutboundCallTimeoutEmitsMetric`이
  coverage job의 부하 조건에서 실패).

## [0.2.1] - 2026-07-30

### Added

- `AuthenticationRequest`/`HandshakeAttempt`에 `Header http.Header` 필드
  추가 — WebSocket upgrade 요청의 header를 그대로 노출한다. 리버스 프록시나
  Ingress controller 뒤에 배포된 경우 `RemoteAddr`는 항상 프록시 자신의
  주소이므로, 신뢰하는 프록시 정책에 따라 `X-Forwarded-For` 등에서 실제
  클라이언트 주소를 판별하려면 header 접근이 필요했다(#1). 라이브러리는 어떤
  프록시를 신뢰할지 결정할 수 없으므로 `X-Forwarded-For` 등을 직접 해석하지는
  않는다 — 그 판단은 `Authenticator`/`HandshakeLimiter` 구현체에 맡긴다.

## [0.2.0] - 2026-07-23

### Added

- opt-in `csms.Metrics`/`csms.MetricsFunc` hook — 세션 연결/해제, inbound
  CALL/SEND, outbound `csms.Call`의 각 단계(전송, 완료, 실패, timeout, 취소,
  `MaxPendingCalls` 초과 거부)를 identity, OCPP version, message type,
  Action, 소요 시간, error code로 관측한다. `Logger`와 동일하게 panic이
  프로토콜 서버에 영향을 주지 않는다. `Record`는 `Server`당 고정된 개수의 워커 goroutine이 공유 큐를 소비하며
  dispatch되어 호출자를 절대 블로킹하지 않는다 — 느리거나 멈춘 구현체도
  handler 처리나 outbound `csms.Call`의 취소 응답성을 지연시키지 않는다(대신
  `Record`는 동시 호출 안전성이 필요하고 순서를 보장하지 않으며, 큐가 가득 차면
  이벤트가 드롭된다). `Server.Shutdown`을 호출하면 이 워커들도 함께 정지한다.
  `Record`에는 항상 `context.Background()`가 전달된다 — 원래 컨텍스트를
  전달하면 timeout/cancel/shutdown을 보고하는 이벤트가 정확히 그 컨텍스트가
  이미 취소된 상태라, `ctx.Err() != nil`이면 아무 것도 안 하는 방어적
  `Record` 구현체가 그 이벤트들을 조용히 놓치게 되기 때문이다. `Config.Metrics`를
  설정하면 inbound CALL 왕복은 약 +6%, outbound `csms.Call` 왕복은 약 +13%
  오버헤드가 생긴다(설정하지 않으면 오버헤드 없음, 실측 벤치마크는 README 참고).
- `Server.Snapshot()`/`ServerSnapshot`과 `Server.Healthy()` — 활성 세션 수,
  세션별 상태, shutdown 여부를 조회하는 서버 상태 API. HTTP endpoint 형식은
  강제하지 않는다.
- [`examples/metrics-hook`](examples/metrics-hook) 예제 추가.
- `MetricEvent.Identity`에 cardinality 위험 경고를 doc comment로 명시하고,
  [`examples/prometheus-hook`](examples/prometheus-hook) 예제를 추가했다 —
  공식 Prometheus adapter 패키지는 만들지 않기로 했다(충전기 identity를
  label로 쓰는 게 안전한지는 배포 규모마다 다른 판단이라 라이브러리가 대신
  정할 수 없음). 예제는 `identity`를 label에서 제외하는 안전한 패턴을
  보여준다.
- [`examples/otel-hook`](examples/otel-hook) 예제를 추가했다 — OpenTelemetry
  tracing도 전용 훅 없이 기존 `csms.Router` middleware(inbound)와 호출자가
  직접 넘기는 `ctx`(outbound `csms.Call`)만으로 span 연결이 가능함을 실제로
  확인(inbound handler span과 그 안에서 실행한 outbound `Call` span이 부모-자식
  관계로 정확히 이어지는 것까지 검증)했다. `MetricEvent.Identity`와 달리 span
  attribute는 값마다 time series를 만들지 않아 identity를 붙여도 안전하다.
- README에 GoDoc, CI, Codecov 배지를 추가했다. CI가
  `go test -coverpkg=./... -coverprofile=coverage.out ./...`로 커버리지를
  측정해 Codecov에 업로드한다(`fail_ci_if_error: false`라 Codecov 계정
  연결 전에도 CI 자체는 실패하지 않는다). `codecov.yml`에서 생성 타입
  365개(`v16`/`v201`/`v21`)와 `examples/`를 커버리지 집계에서 제외해,
  배지가 실제 로직 커버리지에 가까운 값을 보여주도록 했다.
- CI에 `lint` job(`golangci-lint`, 기본 linter set)을 추가했다. Go Report
  Card는 2026-07-01부로 서비스 자체가 sunset되어(외부 요인) README 배지를
  제거하고 golangci-lint로 대체했다. 테스트 파일의 `defer conn.Close()`류는
  `.golangci.yml`에서 errcheck 예외 처리했다.
- `station` 패키지 — 재연결/backoff을 갖춘 실제 OCPP-J Charging Station
  클라이언트. `csms.Call`/`csms.Handle`과 동일한 방식으로 생성된
  v16/v201/v21 타입에 대한 typed outbound `station.Call`과 typed inbound
  `station.Handle`을 제공한다. `station.Handle`로 등록한 핸들러는 재연결
  이후에도 유지되며, 연결이 끊긴 pending Call은 즉시 실패 처리된다(오프라인
  큐잉 없음). Basic Auth/TLS(mTLS 포함)는 `Config.BasicAuth`/
  `Config.TLSConfig`로 설정한다. 여러 charger 운영은 호출자 책임(자체
  `map[string]*station.Station` 관리) — 이 패키지는 프로토콜/세션 동작만
  다룬다. [`examples/station-client`](examples/station-client) 예제 추가.
- `ocpp`의 생성 타입 365개가 공식 OCA JSON Schema와 실제로 일치하는지
  누구나 독립적으로 재검증할 수 있도록, from-scratch generator인
  [`ocpp-schema-gen`](https://github.com/seanlee0923/ocpp-schema-gen)을
  README "OCA Schema 출처" 절에 링크했다.
- handler/hook 관련 문서(`docs/handlers.md`, `docs/sessions.md`,
  `docs/security.md`, README)에 "`ctx` 취소는 신호일 뿐 강제 종료가 아니며,
  handler/hook은 반드시 빠르게 반환해야 한다"는 계약을 명시했다. `OnConnect`/
  `OnDisconnect`/`OnDuplicateSession`, `Authenticator`/`HandshakeLimiter`,
  `Metrics.Record`가 각각 멈췄을 때 정확히 어디까지 영향을 주는지도 정리했다.
- `Router.HandleAfter`와 제네릭 `csms.HandleAfter[Request, Confirmation]` —
  성공한 CALLRESULT가 WebSocket에 실제로 기록된 뒤에만 실행되는 post-response
  callback. 동일 `version + action`에 여러 callback을 등록할 수 있고 등록
  순서대로 실행된다. 각 callback은 세션과 `Config.CallTimeout`에 연결된 새
  context를 받으며, error나 panic은 `LogCallAfterFailed`(`after_handler_error`/
  `after_handler_panic`)로 격리되어 이후 callback 실행에 영향을 주지 않는다.
  이미 응답을 보낸 뒤이므로 After 실패를 CALLERROR로 바꾸지는 않으며, main
  handler 오류나 response write 실패 시에는 After가 실행되지 않는다. After
  callback은 main handler를 실행한 것과 같은 goroutine에서 동기·순차 실행되어
  해당 세션의 `MaxConcurrentHandlers` 슬롯 하나를 계속 점유하고, callback마다
  새 `CallTimeout` 예산을 받는다 — 그래서 callback 안에서 blocking outbound
  CALL을 여러 번 체이닝하면 timeout이 단일 `CallTimeout`을 훌쩍 넘어 누적될 수
  있다. 이를 `docs/handlers.md`와 `docs/production.md`에 명시했다: 각 CALL에
  짧은 개별 deadline을 쓰고 callback/CALL 개수를 작게 유지하며, 긴 작업은
  애플리케이션이 관리하는 bounded worker queue로 넘긴다.
- OCPP 1.6 profile: BootNotificationConfirmation 전송 뒤 실행되는 typed After
  callback `HandleBootNotificationAfter`와, 다른 `Call<Action>`처럼 accepted
  BootNotification을 요구하는 outbound convenience call
  `CallChangeConfiguration`/`CallGetConfiguration`을 추가했다.

### Fixed

- `station.Config.OnConnect`에서 동기 `station.Call`을 실행하면 read loop가 아직
  시작되지 않아 응답을 처리하지 못하고 timeout되던 연결 순서 결함을 수정했다.
- 고정 worker pool인 `Metrics.Record` dispatch를 이벤트별 goroutine으로 잘못
  설명하던 GoDoc과 운영 문서를 실제 구현에 맞췄다.
- 세션 연결 시 `LogSessionConnected`/`MetricSessionConnected` 기록 시점을 read
  loop 시작과 `Config.OnConnect` 호출보다 앞으로 옮겼다. 이전에는 충전기가 업그레이드
  직후 바로 CALL을 보내거나 `OnConnect`에서 blocking `csms.Call`을 사용하면(둘 다
  지원되는 패턴) connected 이벤트보다 다른 이벤트가 먼저 관측될 수 있었다.
- outbound `csms.Call`에서 컨텍스트가 이미 만료된 상태로 전송이 실패하는 경우
  `MetricOutboundCallFailed`가 아니라 `MetricOutboundCallTimeout`/
  `MetricOutboundCallCanceled`로 정확히 분류하도록 수정했다.
- 원격 CALLERROR의 error code 추출에 raw 타입 단언 대신 `errors.As`를 사용하도록
  변경해, 향후 에러가 wrapping되어도 안전하게 동작하도록 했다.
- `golangci-lint` 도입 과정에서 드러난 사용하지 않는 함수(`hasSupportedSubprotocol`)를
  제거하고, `TestIPRateLimiter`의 의도치 않게 동일했던 `||` 조건식을 두 개의
  개별 assertion으로 분리했다(동작 자체는 원래도 올바랐음).
- `csms.Call[Request, *Confirmation]`처럼 confirmation 타입 인자에 포인터를
  넘기면 panic하던 결함을 `isNilType` 가드로 막아 등록 시점 오류로 바꿨다.
- `Router`가 CALL과 SEND로 등록된 handler를 구분하지 않던 결함을 수정했다 —
  충전기가 잘못된 메시지 타입으로 보내면 CALL이 영원히 응답받지 못하거나,
  계산된 confirmation이 조용히 버려질 수 있었다.
- CALL handler의 confirmation이 인코딩에 실패하면 응답 없이 조용히 끊기던
  것을, `InternalError` CALLERROR를 보내도록 수정했다.
- JSON pre-validator의 재귀 깊이에 상한(64)을 둬, 깊게 중첩된 payload로 인한
  스택 소진을 방지했다.
- inbound handler 실행 시간을 `Config.CallTimeout` 기준으로 bound했다 —
  이전에는 세션이 끊기거나 서버가 shutdown될 때만 취소됐다.
- `IPRateLimiter`가 추적하는 client 수에 상한(1024)을 두고 초과 시 가장 오래된
  항목을 evict하도록 했다 — 이전에는 서로 다른 IP가 계속 연결을 시도하면
  메모리가 무제한으로 늘어났다.
- 연결 activate가 경합에서 진 경우 shutdown 원인이 실제 원인 대신 일반 에러로
  기록되던 결함, 그리고 disconnect 사유를 `readLoop`의 raw 에러 대신 먼저
  기록된 진짜 원인(`Session.Err()`)에서 가져오지 않던 결함을 수정했다.
- read loop가 handler 동시 실행 슬롯이 가득 찼을 때 함께 블로킹되던 결함을
  논블로킹 admission(`pendingSlots`)으로 전환해 수정했다 — 가득 차면 CALL을
  즉시 거부한다(`ErrHandlerQueueFull`).
- `station.dispatch`가 inbound CALL마다 무제한으로 goroutine을 spawn하던 것을
  csms와 동일한 bounded pending queue로 전환했다.
- `station`의 outbound 전송에 실제 socket write deadline(`Config.WriteTimeout`,
  기본 10초)을 적용했다 — 이전에는 `ctx` timeout이 블로킹된 write 자체를
  풀어주지 못했다.
- `station`에서 handler가 반환한 `CallError`를 전송 전에 정규화(빈 필드 보정,
  길이 제한)하고, handler 실행 시간을 `Config.CallTimeout`으로 bound했다.
- `station.Server.Shutdown`이 metric dispatch 워커까지 기다렸다가 종료하도록
  수정했다(이전에는 워커가 종료 대상에서 누락돼 있었다).
- `station`이 텍스트가 아닌 WebSocket 프레임(바이너리 등)을 거부하도록 했다 —
  OCPP-J는 텍스트 프레임만 허용한다.
- `station`이 파싱할 수 없는 프레임을 무시하고 계속 읽던 것을, csms와 동일하게
  연결을 끊도록 수정했다.
- `station.New`의 설정 검증에 `Version.Valid()` 체크와
  `ReconnectPolicy.Multiplier`의 NaN/Inf 체크를 추가했다.

### Changed

- Prometheus와 OpenTelemetry를 사용하는 예제를 별도 `examples` Go module로
  분리해 core 사용자가 예제 전용 의존성을 받지 않도록 했다. CI는 두 module을
  각각 build/test한다.
- CALLERROR 코드 산출 로직을 OCPP 버전별로 흩어져 있던 것에서 공유 헬퍼로
  통합했다(동작 변경 없음, 유지보수성 개선).
- `Metrics.Record` dispatch 방식을 이벤트마다 별도 goroutine을 spawn하던 것에서
  `Server`당 고정된 워커 풀이 공유 큐를 소비하는 방식으로 바꿨다(위 Added 항목의
  설명도 갱신했다). 외부에서 관측 가능한 동작은 동일하다.

## [0.1.0] - 2026-07-18

첫 공개 릴리스입니다. Go와 [gorilla/websocket](https://github.com/gorilla/websocket)으로
작성된 OCPP-J CSMS WebSocket 서버 라이브러리로, OCPP 1.6, OCPP 2.0.1(Edition 4),
OCPP 2.1(Edition 2)을 하나의 전송 계층에서 지원합니다.

### Added

- 공통 OCPP-J 프레이밍(CALL/CALLRESULT/CALLERROR, OCPP 2.1 SEND)과 WebSocket CSMS
  서버, 세션 lifecycle(ping/pong, idle timeout, graceful shutdown, 중복 세션 정책)
- 공식 OCA JSON Schema 기반 생성 Go 타입 365개(OCPP 1.6 request/confirmation
  28/28, 2.0.1 64/64, 2.1 91/90)와 외부 validator 없이 동작하는 순수 Go 검증 코드
- OCPP 1.6 Core Profile: BootNotification/Heartbeat/StatusNotification/Authorize/
  StartTransaction/MeterValues/StopTransaction/DataTransfer 및 Reset 등 outbound 제어
- OCPP 2.0.1 Edition 4 Core Profile: BootNotification/TransactionEvent/
  MeterValues/NotifyReport 및 GetVariables/RequestStartTransaction 등 outbound 제어
- OCPP 2.1 Edition 2 Core Profile 및 확장 기능군: smart charging/에너지 전송,
  우선 충전·동적 스케줄, DER 제어, 요금·비용·결제, 배터리 교환, 주기 이벤트
  스트림(SEND), 인증서/PKI, firmware 업데이트
- Security Profile 0(Unsecured)/1(Basic Auth)/2(TLS+Basic Auth)/3(TLS+mTLS)와
  주입 가능한 `Authenticator`, `HandshakeLimiter`, 동시성 안전 built-in
  `IPRateLimiter`
- 페이로드·자격증명·인증서·idToken을 제외하는 라이브러리 중립 structured logger hook
- 핫패스 벤치마크(frame encode/decode, schema 검증, Router dispatch, WebSocket
  loopback 왕복) 및 30분 race soak 테스트 하네스
- GitHub Actions CI(`gofmt`/`go vet`/`go build`/`go test`/`go test -race`/
  `govulncheck`)
- 한국어 원본 + 영어 번역(`docs/en/`) 상세 문서 11종과 실행 가능한 예제
- MIT 라이선스

### Fixed

- OCPP 2.0.1/2.1 `customData`의 vendor 확장 필드가 marshal/unmarshal 시 유실되던
  결함(`internal/customdata` 도입)
- OCPP 2.1 wrapper 4건의 방향 오류(NotifyAllowedEnergyTransfer, GetTariffs,
  NotifyWebPaymentStarted, GetCertificateChainStatus)
- OCPP 1.6/2.0.1/2.1 전체 wrapper Handle/Call 방향 전수 검증 및 CALLERROR 코드
  버전별(OCPP 1.6 `FormationViolation`/`OccurenceConstraintViolation` vs 2.x
  `FormatViolation`/`OccurrenceConstraintViolation`) 분류
- GitHub Actions Linux 러너 `-race` 환경에서만 드러나던 WebSocket 세션 등록 확인
  테스트의 레이스
- `crypto/tls`의 Encrypted Client Hello 관련 CVE(`GO-2026-5856`)를 반영해 Go
  1.26.5로 툴체인 상향
- soak 테스트 실행 시 `-timeout` 플래그 누락 문서 오류

### Changed

- `profiles/ocpp16|ocpp201|ocpp21`의 `Call<Action>` 메서드 45개 내부 구현을
  공통 제네릭 헬퍼(`callBooted`)로 정리. 공개 메서드 이름·시그니처와 동작은
  변경되지 않았다.

[Unreleased]: https://github.com/seanlee0923/ocpp/compare/v0.9.1...HEAD
[0.9.1]: https://github.com/seanlee0923/ocpp/compare/v0.9.0...v0.9.1
[0.9.0]: https://github.com/seanlee0923/ocpp/compare/v0.8.0...v0.9.0
[0.8.0]: https://github.com/seanlee0923/ocpp/compare/v0.7.1...v0.8.0
[0.7.1]: https://github.com/seanlee0923/ocpp/compare/v0.7.0...v0.7.1
[0.7.0]: https://github.com/seanlee0923/ocpp/compare/v0.6.1...v0.7.0
[0.6.1]: https://github.com/seanlee0923/ocpp/compare/v0.6.0...v0.6.1
[0.6.0]: https://github.com/seanlee0923/ocpp/compare/v0.5.1...v0.6.0
[0.5.1]: https://github.com/seanlee0923/ocpp/compare/v0.5.0...v0.5.1
[0.5.0]: https://github.com/seanlee0923/ocpp/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/seanlee0923/ocpp/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/seanlee0923/ocpp/compare/v0.2.1...v0.3.0
[0.2.1]: https://github.com/seanlee0923/ocpp/compare/v0.2.0...v0.2.1
[0.2.0]: https://github.com/seanlee0923/ocpp/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/seanlee0923/ocpp/releases/tag/v0.1.0
