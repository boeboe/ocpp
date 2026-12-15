# Sessions and connection lifecycle

[한국어](../sessions.md) | **English**

`Server` keeps at most one active `Session` per identity. By default an
identity is limited to the characters of the OCPP identifierString except `:`
(`a-z A-Z 0-9 * - _ = + | @ .`), plus `~`, and at most 255 UTF-8 bytes.

```go
session, ok := server.Session("CP-001")
sessions := server.Sessions()
info := session.Info()
```

`SessionInfo` includes the version, principal, remote address, connection
time, last send/receive time, last pong time, and state. The returned
principal attributes and session slice are copies, so they never mutate the
internal registry.

A duplicate identity is rejected with HTTP 409 by default. Only when needed
does a policy callback approve replacing the existing connection.

```go
OnDuplicateSession: func(ctx context.Context, attempt csms.DuplicateSessionAttempt) (
    csms.DuplicateSessionDecision, error,
) {
    return csms.ReplaceExistingSession, nil
},
```

The existing session is not closed until the new WebSocket upgrade
succeeds. A replaced session's error is `ErrSessionReplaced`.

If `Call`s are still waiting for a response when the session is replaced, the old
connection stays open for up to three more seconds: a station that answers and
reconnects at once can have its new connection ready before the response has
been read. Meanwhile the old session only receives responses. A new `Call` on it
fails with `ErrSessionReplaced`, and CALLs arriving on the old connection are not
handled. With no `Call` waiting, it is closed at once.

`OnConnect` is called synchronously after the read loop has already
started, so it does not block inbound message processing — but the
goroutine serving that connection does not move on to the next step
(waiting for the connection to close, calling `OnDisconnect`, unregistering
the session) until `OnConnect` returns. If `OnConnect` never returns, that
session never gets an `OnDisconnect` call and is never removed from the
registry, even after the underlying connection has actually closed.
`OnConnect`, `OnDisconnect`, and `OnDuplicateSession` must all return
promptly; hand off anything slow to its own goroutine.

`PingInterval`, `PongTimeout`, and `IdleTimeout` manage connection health, but
they measure different things. `PingInterval` is how often the server sends a
WebSocket ping, `PongTimeout` is the read deadline that expires when the
station sends no frame at all (pong, ping, or OCPP message), and `IdleTimeout` measures silence in **OCPP messages**. `IdleTimeout`
therefore does not count pongs as activity: a charging station whose ping/pong
is perfectly healthy but that sends no OCPP message (no Heartbeat, no
StatusNotification) is still closed with `ErrIdleTimeout`. That is deliberate —
it is how a connection that is alive at the WebSocket layer but dead at the
OCPP layer gets cleaned up. The client-side counterparts are
`station.Config.PingInterval`/`PongTimeout`.
`Session.Done()` closes on termination and `Session.Err()` holds the cause.
`Session.Context()` can be used as the cancellation basis for handlers and
background work.

`Server.Shutdown(ctx)` rejects new connections with HTTP 503 and waits for active
sessions and handlers to finish. It is safe to call repeatedly, but a
shut-down Server cannot be reused.

`Server.Snapshot()` returns a `ServerSnapshot` with the active session count,
each session's `SessionInfo`, and whether the server is shutting down.
`Server.Healthy()` is a simple bool that turns `false` as soon as `Shutdown`
is called. Neither imposes an HTTP endpoint — wire them into whatever
health/readiness route your application needs.

Runnable code is available in
[`examples/duplicate-session`](../../examples/duplicate-session),
[`examples/graceful-shutdown`](../../examples/graceful-shutdown), and
[`examples/metrics-hook`](../../examples/metrics-hook) (a status endpoint
example).

## Stations without a subprotocol

OCPP-J requires a Charging Station to name its version as a WebSocket
subprotocol, and a connection without one is rejected. If you have to accept
devices that send none, choose their version in `Config.FallbackVersion`.

```go
var legacy = regexp.MustCompile(`^OLD-\d+$`)

server, err := csms.New(csms.Config{
    FallbackVersion: func(identity string, r *http.Request) (protocol.Version, bool) {
        if legacy.MatchString(identity) {
            return protocol.OCPP16, true
        }
        return "", false // reject
    },
})
```

It is asked only when no subprotocol is offered at all; a station offering an
unsupported one is still rejected. It runs before authentication, so the
identity is not yet verified.
