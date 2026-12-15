# 세션과 연결 생명주기

**한국어** | [English](en/sessions.md)

`Server`는 identity마다 하나의 활성 `Session`을 관리한다. identity는 기본적으로 `:`를 뺀 OCPP
identifierString 문자(`a-z A-Z 0-9 * - _ = + | @ .`)와 `~`, 최대 255 UTF-8 byte로 제한된다.

```go
session, ok := server.Session("CP-001")
sessions := server.Sessions()
info := session.Info()
```

`SessionInfo`에는 version, principal, remote address, 연결·최근 송수신·pong 시간과 상태가
있다. 반환된 principal attribute와 session slice는 복사본이므로 내부 registry를 직접
수정하지 않는다.

중복 identity는 기본적으로 HTTP 409로 거부한다. 필요한 경우에만 정책 callback으로 기존
연결 교체를 승인한다.

```go
OnDuplicateSession: func(ctx context.Context, attempt csms.DuplicateSessionAttempt) (
    csms.DuplicateSessionDecision, error,
) {
    return csms.ReplaceExistingSession, nil
},
```

새 WebSocket upgrade가 성공하기 전에는 기존 세션을 종료하지 않는다. 교체된 세션의 오류는
`ErrSessionReplaced`다.

교체 시점에 응답을 기다리는 `Call`이 있으면 기존 연결을 최대 3초 더 열어 둔다. 충전기가
응답을 보내고 바로 재접속하면, 새 연결이 준비됐을 때 그 응답이 아직 읽히기 전일 수 있기
때문이다. 그동안 기존 세션은 응답만 받는다. 새 `Call`은 `ErrSessionReplaced`로 실패하고,
기존 연결로 들어온 CALL은 처리하지 않는다. 기다리는 `Call`이 없으면 바로 닫는다.

`OnConnect`는 read loop가 이미 시작된 뒤 별도로 동기 호출되므로 inbound 메시지 처리를
막지는 않지만, 그 연결을 서빙하는 goroutine은 `OnConnect`가 반환할 때까지 다음 단계(연결
종료 대기, `OnDisconnect` 호출, 세션 등록 해제)로 진행하지 않는다. `OnConnect`가 반환하지
않으면 해당 세션은 실제 연결이 끊긴 뒤에도 `OnDisconnect`가 호출되지 않고 registry에서
제거되지 않는다 — `OnConnect`/`OnDisconnect`/`OnDuplicateSession`은 모두 빠르게 반환해야
하며, 오래 걸리는 작업은 별도 goroutine으로 넘겨야 한다.

`PingInterval`, `PongTimeout`, `IdleTimeout`으로 연결 상태를 관리한다. 셋의 판정 기준은
서로 다르다. `PingInterval`은 서버가 WebSocket ping을 보내는 주기이고, `PongTimeout`은
충전소에서 아무 frame(pong, ping, OCPP 메시지)도 오지 않을 때의 read deadline이며, `IdleTimeout`은 **OCPP 메시지** 기준 무통신
시간이다. 즉 `IdleTimeout`은 pong을 활동으로 세지 않으므로, ping/pong은 정상이지만
Heartbeat 같은 OCPP 메시지를 전혀 보내지 않는 충전소는 `ErrIdleTimeout`으로 종료된다 —
이는 "WebSocket은 살아 있으나 OCPP 레벨에서는 죽은" 연결을 걸러내기 위한 의도된 동작이다.
클라이언트 쪽 대응 설정은 `station.Config.PingInterval`/`PongTimeout`이다. `Session.Done()`은
종료 시 닫히고 `Session.Err()`에 원인이 남는다. `Session.Context()`는 handler와 background
작업의 취소 기준으로 사용할 수 있다.

`Server.Shutdown(ctx)`은 새 연결을 HTTP 503으로 거부하고 활성 세션과 handler가 끝날 때까지 기다린다.
반복 호출은 안전하지만 종료한 Server는 재사용할 수 없다.

`Server.Snapshot()`은 활성 세션 수, 각 세션의 `SessionInfo`와 shutdown 여부를 담은
`ServerSnapshot`을 반환한다. `Server.Healthy()`는 `Shutdown`이 호출된 순간부터 `false`를
반환하는 단순 bool이다. 둘 다 HTTP endpoint를 강제하지 않으므로 health/readiness probe
경로는 애플리케이션이 직접 연결한다.

실행 가능한 코드는 [`examples/duplicate-session`](../examples/duplicate-session),
[`examples/graceful-shutdown`](../examples/graceful-shutdown)과
[`examples/metrics-hook`](../examples/metrics-hook)(상태 endpoint 예시)를 참고한다.

## 서브프로토콜이 없는 충전소

OCPP-J는 충전소가 WebSocket 서브프로토콜로 버전을 알려야 한다고 정하며, 없으면 접속을
거부한다. 이를 보내지 않는 기기를 받아야 하면 `Config.FallbackVersion`에서 버전을 정한다.

```go
var legacy = regexp.MustCompile(`^OLD-\d+$`)

server, err := csms.New(csms.Config{
    FallbackVersion: func(identity string, r *http.Request) (protocol.Version, bool) {
        if legacy.MatchString(identity) {
            return protocol.OCPP16, true
        }
        return "", false // 거부
    },
})
```

서브프로토콜을 하나도 보내지 않은 경우에만 호출한다. 지원하지 않는 값을 보낸 기기는
그대로 거부한다. 인증 전에 호출되므로 identity는 아직 검증되지 않은 값이다.
