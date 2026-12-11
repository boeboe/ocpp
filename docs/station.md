# Charging Station 클라이언트

**한국어** | [English](en/station.md)

`station` 패키지는 재연결/backoff을 갖춘 실제 OCPP-J Charging Station 클라이언트입니다.
`csms.Call`/`csms.Handle`과 동일한 방식으로 생성된 v16/v201/v21 타입에 대해 typed
outbound `station.Call`과 typed inbound `station.Handle`을 제공합니다.

```go
st, err := station.New(station.Config{
    URL: "wss://csms.example.com", Identity: "STATION-01", Version: protocol.OCPP16,
    ReconnectPolicy: &station.ReconnectPolicy{InitialDelay: time.Second, MaxDelay: 30 * time.Second, Multiplier: 2},
})
go st.Run(ctx) // 연결이 끊기면 ReconnectPolicy에 따라 자동 재연결

confirmation, err := station.Call[v16.BootNotificationRequest, v16.BootNotificationConfirmation](
    ctx, st, v16.BootNotificationRequest{ChargePointVendor: "Acme", ChargePointModel: "X1"},
)
```

`CallTimeout`(30초), `MaxPendingCalls`(100), `HandshakeTimeout`(10초)의 기본값은 `csms`와
같습니다.

`ReconnectPolicy`의 0 값 필드는 기본값(첫 지연 1초, 최대 60초, 배수 2)을 씁니다. CSMS
재시작 뒤 충전기들이 한꺼번에 몰리지 않도록 매 지연에 `RandomRange`(기본값
`InitialDelay`) 이하의 임의 시간을 더하며, 음수로 두면 끕니다.

`station.Handle`로 등록한 핸들러는 재연결 이후에도 유지됩니다. 재연결 중 끊긴 연결의
pending Call은 즉시 실패 처리되며(오프라인 큐잉 없음), Basic Auth/TLS(mTLS 포함)는
`Config.BasicAuth`/`Config.TLSConfig`로 설정합니다.

## 접속 실패 처리

접속에 실패할 때마다 `OnConnectError`가 호출됩니다. CSMS가 HTTP 응답으로 거절했다면
`*station.HandshakeError`에 상태 코드가 있습니다. `ReconnectPolicy`를 쓰면 `Run`이 계속
재시도하므로, 실패를 알 수 있는 곳은 이 콜백입니다.

```go
OnConnectError: func(st *station.Station, err error) {
    var refused *station.HandshakeError
    if errors.As(err, &refused) && refused.StatusCode == http.StatusUnauthorized {
        log.Print("비밀번호가 거절됐습니다")
    }
},
```

## 연결이 끝난 이유

`OnDisconnect`는 맺어졌던 연결이 끝날 때 그 이유를 받습니다.

| 상황 | `OnDisconnect`가 받는 에러 |
|---|---|
| `Stop()` | `station.ErrStopped` |
| `Reconnect()` | `station.ErrReconnectRequested` |
| `Run`에 넘긴 context 종료 | `ctx.Err()` |
| CSMS가 `PongTimeout` 동안 조용함 | `station.ErrPongTimeout` |
| 그 밖의 끊김 | 연결을 끊은 에러 |

`Run`은 `Stop`이면 `ErrStopped`, context가 끝나면 `ctx.Err()`를 반환합니다. 그 밖의 에러로
끝나는 것은 `ReconnectPolicy`가 없을 때뿐입니다.

## 다시 시작하고 설정 바꾸기

`Stop`한 station은 `Reset`을 부르면 다시 `Run`할 수 있고, 등록한 핸들러는 유지됩니다.

```go
st.Stop()
st.Reset()
go st.Run(ctx)
```

`Reset` 전까지는 `Stop`이 계속 유효해서, `go st.Run(ctx)` 직후의 `Stop`도 무시되지 않습니다.

서버 주소, 비밀번호, TLS 설정, keepalive는 바꿀 수 있으며 다음 연결부터 적용됩니다. 바로 적용하려면
`Reconnect`를 호출합니다.

```go
st.SetBasicAuth(&station.BasicCredentials{Username: "STATION-01", Password: newPassword})
st.Reconnect()
```

`SetURL`, `SetTLSConfig`, `SetKeepalive`도 같은 방식입니다. `Reconnect`는 처리 중인 CALL의
응답을 보낸 뒤 끊으므로, CSMS의 `ChangeConfiguration`(비밀번호 변경)을 받은 핸들러 안에서
호출해도 됩니다. OCPP 버전과 identity는 바꿀 수 없습니다. 클라이언트 인증서만 갱신한다면
`tls.Config.GetClientCertificate`를 쓰면 접속할 때마다 새 인증서를 읽습니다.

## 연결 유지 (keepalive)

station은 `Config.PingInterval`(기본 30초)마다 WebSocket ping을 보내고, CSMS가
`Config.PongTimeout`(기본 90초) 동안 아무것도 보내지 않으면 연결을
`station.ErrPongTimeout`으로 끊어 `ReconnectPolicy`에 태웁니다. `csms.Config`와 같이 0은
기본값, 음수는 끄기이며, `PongTimeout`은 `PingInterval`보다 커야 합니다.

```go
st, err := station.New(station.Config{
    URL: "wss://csms.example.com", Identity: "STATION-01", Version: protocol.OCPP16,
    PingInterval: 10 * time.Second, // 기본값보다 자주 확인
    PongTimeout:  30 * time.Second,
})
```

둘 다 끄려면 `PingInterval: -1, PongTimeout: -1`로 설정합니다. `PongTimeout`은 pong뿐 아니라
**모든 inbound frame**(OCPP 메시지, CSMS의 ping, pong)으로 갱신됩니다. 그래서 ping을 끄고
`PongTimeout`만 두면, CSMS가 그 시간 안에 무언가를 보내야 연결이 유지됩니다.

> **WebSocket ping은 OCPP Heartbeat이 아닙니다.** CSMS가 OCPP 레벨 idle timeout을
> 적용한다면(이 라이브러리의 `csms.Config.IdleTimeout`도 그중 하나로, pong을 활동으로 세지
> **않습니다**) ping/pong으로는 만족되지 않습니다. BootNotification 응답의 `Interval`
> 주기로 실제 Heartbeat을 `station.Call`로 보내야 하며, 이는 애플리케이션 책임입니다.

## 로그와 메트릭

`Config.Logger`와 `Config.Metrics`로 연결과 메시지 이벤트를 받습니다. 타입은 `protocol`에
있고 `csms`도 같은 것을 쓰므로, 구현 하나를 양쪽에 연결할 수 있습니다.

```go
st, err := station.New(station.Config{
    URL: "wss://csms.example.com", Identity: "STATION-01", Version: protocol.OCPP16,
    Logger: protocol.LoggerFunc(func(ctx context.Context, record protocol.LogRecord) {
        slog.Info(string(record.Event), "station", record.Identity,
            "action", record.Action, "reason", record.Reason)
    }),
    Metrics: protocol.MetricsFunc(func(ctx context.Context, event protocol.MetricEvent) {
        // event.Type, event.Action, event.ErrorCode, event.Duration을 집계합니다.
    }),
})
```

| 무슨 일 | Log event | Metric |
|---|---|---|
| 연결됨 / 끊김 | `session.connected`, `session.disconnected` | `MetricSessionConnected`, `MetricSessionDisconnected` |
| 접속 시도 실패 | `session.connect_failed` | `MetricSessionConnectFailed` |
| CSMS의 CALL 처리 | `call.received`, `call.completed`, `call.rejected` | `MetricCallReceived`, `MetricCallCompleted`, `MetricCallRejected` |
| `station.Call` | — | `MetricOutboundCall…` |
| 무시한 메시지, CALLRESULTERROR | `message.ignored`, `call.result_error` | — |

로그에는 payload, 비밀번호, handler의 에러 문자열이 들어가지 않습니다. 원본 메시지가
필요하면 `Config.OnFrame`을 쓰세요.

두 hook 모두 **동기 호출**이므로 오래 걸리는 작업을 넣으면 station이 그만큼 느려집니다.

## 여러 충전기 운영

여러 charger를 동시에 운영하려면 호출자가 직접 `map[string]*station.Station`을 관리합니다.
이 라이브러리는 프로토콜과 세션 동작만 책임집니다.
[`examples/station-client`](../examples/station-client)를 참고하세요.
