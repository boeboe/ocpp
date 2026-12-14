# Changelog

[한국어](CHANGELOG.md) | **English**

This project follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/)
and [Semantic Versioning](https://semver.org/). During `v0.x`, API changes may
land via release notes; from `v1` on, source compatibility is preserved within
the same major version.

## [Unreleased]

## [0.9.1] - 2026-12-14

Upgrading from v0.9.0 needs no code changes.

### Fixed

- Replacing a session discarded a response that was already on its way, failing
  the pending `Call` with `ErrSessionReplaced`. With a `Call` waiting, the old
  connection now stays open for up to three seconds to receive responses only.
  ([#42](https://github.com/seanlee0923/ocpp/issues/42))

## [0.9.0] - 2026-12-14

Adds logging and metrics to `station` and aligns the profile wrappers across
versions. **Upgrading from v0.8 needs no code changes.**

### Added

- Added `Logger` and `Metrics` to `station.Config`. The logging and metric types
  moved to `protocol`; the names in `csms` remain as aliases, so existing code
  keeps working. `LogSessionConnectFailed` and `MetricSessionConnectFailed` are
  new, for failed connection attempts.
  ([#38](https://github.com/seanlee0923/ocpp/issues/38))
- Aligned the profile wrappers across versions: an action wrapped for one
  version is now wrapped for every version that has it.
  ([#37](https://github.com/seanlee0923/ocpp/issues/37))
  - `ocpp201`: 13 `Handle` and 15 `Call` wrappers covering `DataTransfer`,
    smart charging, certificates, firmware and logs
  - `ocpp21`: handlers for `DataTransfer`, `LogStatusNotification` and
    `SecurityEventNotification`, and `CallChangeAvailability`,
    `CallDataTransfer`, `CallGetLog`, `CallUnlockConnector`
  - `ocpp16`: `HandleFirmwareStatusNotification`, `CallSetChargingProfile`,
    `CallClearChargingProfile`, `CallUpdateFirmware`
  - `HandleBootNotificationAfter` for `ocpp201` and `ocpp21`
- Added `String` to the enumerated types: `csms.SessionState`,
  `MetricEventType`, `LogLevel`, `SecurityProfile`, `DuplicateSessionDecision`,
  `protocol.MessageTypeID`, `PayloadDirection` and each profile's
  `RegistrationState`. They now print as names instead of numbers with `%v`.
  ([#36](https://github.com/seanlee0923/ocpp/issues/36))

### Fixed

- Profiles refused with `SecurityError` what a `Pending` station sent in answer
  to `GetLog`, `UpdateFirmware`, `SignedUpdateFirmware`, `PublishFirmware`,
  `GetChargingProfiles` or `GetDERControl`.
  ([#41](https://github.com/seanlee0923/ocpp/issues/41))
- `csms.Server.SessionCount` built a list of every session to count them. It now
  keeps a counter, so its cost no longer grows with the number of connections.
  ([#39](https://github.com/seanlee0923/ocpp/issues/39))
- A session that ended while its replacement was being set up stayed in
  `Sessions`, `Session` and `SessionCount` if the replacement then failed to
  upgrade. ([#40](https://github.com/seanlee0923/ocpp/issues/40))

## [0.8.0] - 2026-12-11

Cleans up the public API ahead of v1.0.0. **When upgrading from v0.7, read
"Changed" below:** the types of `csms.Middleware` and `protocol.CallError.Code`
changed, and `station` keepalive is now on by default.

### Added

- Added `station.ErrInvalidConfiguration`, so configuration errors from `New`,
  `SetURL` and `SetKeepalive` can be matched with `errors.Is`.
  ([#29](https://github.com/seanlee0923/ocpp/issues/29))
- Added `station.HandshakeError`, which carries the HTTP status (such as 401)
  and headers when the CSMS refuses a connection.
- Added `station.Config.OnConnectError`, called each time an attempt to connect
  fails. With a `ReconnectPolicy`, failures were not reported before.
  ([#27](https://github.com/seanlee0923/ocpp/issues/27))

### Fixed

- On OCPP 2.0.1/2.1, an unknown message type is now ignored without a response
  instead of answered with a `MessageTypeNotSupported` CALLERROR, which the
  OCPP-J errata removed. `protocol.MessageTypeNotSupported` is deprecated.
  ([#35](https://github.com/seanlee0923/ocpp/issues/35))
- Fixed `Run` not returning until `HandshakeTimeout` (10s by default) when
  `Stop` was called, or the context canceled, while the TCP connection was being
  established. ([#31](https://github.com/seanlee0923/ocpp/issues/31))

### Changed

- **Behavior change:** `station` keepalive is now on by default, pinging every
  30s and closing the connection after 90s of silence, as `csms` does. In
  `PingInterval`, `PongTimeout` and `SetKeepalive`, zero now selects the default
  and a negative value disables (before, zero disabled and negative was an
  error). Set both to `-1` for the old behavior. Setting only a `PongTimeout` of
  30s or less, or only a `PingInterval` of 90s or more, is now an error.
  ([#34](https://github.com/seanlee0923/ocpp/issues/34))
- **Breaking:** `csms.Middleware` is now `func(csms.Route, Handler) Handler`
  instead of `func(protocol.Version, string, Handler) Handler`. `Route` has
  `Version`, `Action` and `MessageType` (CALL or SEND).
  ([#32](https://github.com/seanlee0923/ocpp/issues/32))
- **Breaking:** `protocol.CallError.Code` and `CallResultError.Code` are now
  `protocol.ErrorCode` instead of `string`. String literals still compile; a
  `string` variable needs `protocol.ErrorCode(...)`.
  ([#33](https://github.com/seanlee0923/ocpp/issues/33))
- `station.New` now checks the URL as `SetURL` does: anything but a `ws://` or
  `wss://` address, or one with credentials, a query or a fragment, is an error
  before any connection is attempted.
  ([#28](https://github.com/seanlee0923/ocpp/issues/28))

## [0.7.1] - 2026-12-11

### Fixed

- Fixed `station.Handle` answering every request that breaks the schema with
  `InternalError`. Like `csms.Handle`, it now answers
  `TypeConstraintViolation`, `OccurrenceConstraintViolation`,
  `PropertyConstraintViolation` or `FormatViolation` (with OCPP 1.6's spellings
  on 1.6). ([#25](https://github.com/seanlee0923/ocpp/issues/25))
- Fixed `station`'s `OnDisconnect` receiving a read error such as `use of closed
  network connection` after `Stop` or context cancellation. It now receives
  `ErrStopped` or `ctx.Err()`.
  ([#26](https://github.com/seanlee0923/ocpp/issues/26))

## [0.7.0] - 2026-12-11

### Added

- Added the 11 messages of the OCPP 1.6 Security Whitepaper (edition 4) to
  `v16`: `CertificateSigned`, `DeleteCertificate`, `ExtendedTriggerMessage`,
  `GetInstalledCertificateIds`, `GetLog`, `InstallCertificate`,
  `LogStatusNotification`, `SecurityEventNotification`, `SignCertificate`,
  `SignedFirmwareStatusNotification`, `SignedUpdateFirmware`.
- Added their `Handle...`/`Call...` methods to `profiles/ocpp16`. Messages
  requested with `CallExtendedTriggerMessage` are accepted while `Pending`.
  ([#16](https://github.com/seanlee0923/ocpp/issues/16))

## [0.6.1] - 2026-12-11

### Fixed

- Go toolchain bumped to 1.26.12 to address two standard library
  vulnerabilities in `net/http` (`GO-2026-7051`, `GO-2026-7052`). Consumers
  should use 1.26.12 or later too.
- Fixed `station` dropping the connection without a WebSocket close frame on
  `Stop`, `Reconnect` and context cancellation, which a CSMS records as an
  abnormal closure (1006). It now sends 1000, or 1002 when it disconnects
  because of an invalid message.
  ([#24](https://github.com/seanlee0923/ocpp/issues/24))

## [0.6.0] - 2026-12-10

### Added

- Added `AllowAllWhilePending` to each profile, which accepts every inbound
  message while `Pending`.
- Added `CallTriggerMessage` and `CallGetReport` to the OCPP 2.0.1 and 2.1
  profiles.
- Added `station.Station.Reset`, which lets a stopped station `Run` again with
  its handlers kept.
- Added `station.Station.Reconnect`, `SetURL`, `SetBasicAuth`, `SetTLSConfig`,
  and `SetKeepalive`, which change the server URL, password, TLS and keepalive
  without building a new station.
- Added `station.ErrAlreadyRunning` and `station.ErrReconnectRequested`.
  ([#17](https://github.com/seanlee0923/ocpp/issues/17))

### Fixed

- While `Pending`, profiles blocked every CSMS call with `ErrNotBooted` and
  rejected even messages the CSMS had asked for. As the specification allows,
  configuration and other calls can now be sent (only remote start and stop
  cannot), and messages requested with `TriggerMessage`, `GetBaseReport`, or
  `GetReport` are accepted. ([#23](https://github.com/seanlee0923/ocpp/issues/23))
- Without a `ReconnectPolicy`, `Run` returned a socket error instead of
  `ErrStopped` or the context error when `Stop` or cancellation came during a
  dial.

### Changed

- The OCPP 2.0.1 and 2.1 profiles reject messages from a station that is not
  accepted with `SecurityError`, as the specification requires, instead of
  `ProtocolError`. 1.6 is unchanged.

## [0.5.1] - 2026-12-10

### Fixed

- A write that timed out left the connection unable to send anything while
  still open (`csms`, `station`). If the deadline has already passed, for
  example after a slow `OnFrame` or while a `Call` waited its turn, nothing is
  written and `context.DeadlineExceeded` is returned; if a write does fail, the
  connection is closed so it can be re-established.
  ([#18](https://github.com/seanlee0923/ocpp/issues/18))
- A handler for a message still waiting for a slot could run after the
  connection had closed (`csms`, `station`). Since 0.5.0 this happened often
  with `MaxConcurrentHandlers: 1`.
  ([#19](https://github.com/seanlee0923/ocpp/issues/19))
- `CallError.Details` given as `[]byte` was encoded as a base64 string and so
  sent as an empty object. It is now treated as JSON.
  ([#20](https://github.com/seanlee0923/ocpp/issues/20))
- `SessionInfo.LastPongAt` was not updated when `PongTimeout` was disabled.
  ([#21](https://github.com/seanlee0923/ocpp/issues/21))
- The registration restorer could be called several times for one session when
  messages arrived together.
  ([#22](https://github.com/seanlee0923/ocpp/issues/22))

## [0.5.0] - 2026-12-10

### Added

- Added `csms.Config.FallbackVersion`, which lets an application accept a
  Charging Station that offers no WebSocket subprotocol by choosing its OCPP
  version. Unset, such stations are rejected as before.
  ([#14](https://github.com/seanlee0923/ocpp/issues/14))
- Added `csms.Config.IgnoreInvalidMessages` and
  `station.Config.IgnoreInvalidMessages`, which drop a message that is not valid
  OCPP-J and keep the connection open.
  ([#15](https://github.com/seanlee0923/ocpp/issues/15))
- Added `csms.Config.OnFrame`, `station.Config.OnFrame`, and `protocol.Frame`,
  which observe the raw content of every message sent and received, including
  inbound ones that fail to parse. ([#12](https://github.com/seanlee0923/ocpp/issues/12))
- A negative `csms.Config.PingInterval` or `PongTimeout` now disables it. There
  was previously no way to turn them off. ([#10](https://github.com/seanlee0923/ocpp/issues/10))
- Added `csms.Config.AllowConcurrentCalls` and
  `station.Config.AllowConcurrentCalls`, which restore the previous behavior of
  sending CALLs concurrently.
- Added `SetRegistrationRestorer` to each profile, so an application can supply
  the registration state of a session that has not sent a BootNotification.
- Added OCPP 2.1 `CALLRESULTERROR` (message type 5): `protocol.CallResultError`,
  `csms.Config.OnCallResultError`, and `station.Config.OnCallResultError`.
  Until now it was answered with `MessageTypeNotSupported`.
- Added `protocol.DecodeVersion`, which reports a message type the negotiated
  version does not define as an `*UnsupportedMessageTypeError`.
- Added `station.ReconnectPolicy.RandomRange`, a random addition to every
  reconnect delay.

### Fixed

- With `MaxConcurrentHandlers: 1`, inbound messages could still be handled out
  of order. They are now handled one at a time in arrival order, in both `csms`
  and `station`. ([#13](https://github.com/seanlee0923/ocpp/issues/13))
- A `csms` handler returning `CallError.Details` that is not an object (a
  string, an array) no longer leaves the CALL unanswered because the CALLERROR
  could not be encoded; an empty object is sent.
- Profiles no longer reject every message from a reconnected Charging Station
  with `ProtocolError`. OCPP-J says not to send BootNotification again on
  reconnect, but the registration state lived only on the session, so
  conforming stations stopped working after a CSMS restart or a network blip.
  ([#3](https://github.com/seanlee0923/ocpp/issues/3))
- `csms` no longer closes with `ErrPongTimeout` a station that keeps sending
  messages or pings but no pongs. As in `station`, any inbound frame now resets
  `PongTimeout`.
  ([#4](https://github.com/seanlee0923/ocpp/issues/4))
- An unknown message type no longer disconnects an OCPP 1.6 connection; it is
  ignored, as OCPP-J requires. The same applies to a SEND received on 1.6.
  ([#5](https://github.com/seanlee0923/ocpp/issues/5))
- A `station.ReconnectPolicy` with a zero `InitialDelay`, such as
  `&station.ReconnectPolicy{}`, no longer reconnects in a loop with no delay.
  ([#6](https://github.com/seanlee0923/ocpp/issues/6))

### Changed

- The CALLERROR types of `csms` and `station` are now shared types in
  `protocol`: `protocol.ErrorCode`, `protocol.HandlerError` (`CallError`), and
  `protocol.RemoteError` (`RemoteCallError`). The package names are aliases, so
  one `errors.As` matches either. Code using `csms` compiles unchanged. In
  `station`, `Code` changed from `string` to `ErrorCode`, so code assigning a
  `string` variable needs `protocol.ErrorCode(code)`; `CallError.Details`
  changed from `json.RawMessage` to `any`; and the error text of
  `station.RemoteCallError` now starts with `OCPP CALLERROR`.
  ([#9](https://github.com/seanlee0923/ocpp/issues/9))
- Lowered the minimum Go version in `go.mod` from 1.26.11 to 1.26.0, with
  `toolchain go1.26.11` kept separately, so consumers are not forced onto a
  patch release. Standard library security fixes depend on your own toolchain,
  so 1.26.11 or later is recommended. ([#11](https://github.com/seanlee0923/ocpp/issues/11))
- `csms.Call` and `station.Call` send one CALL at a time per connection. OCPP-J
  says not to send a CALL until the previous one is answered or has timed out
  (SHALL NOT in 2.0.1 and 2.1). Later calls wait their turn, and the wait counts
  against their context deadline. ([#7](https://github.com/seanlee0923/ocpp/issues/7))
- Profiles now block only sessions whose BootNotification they answered with
  `Pending` or `Rejected`. A session that has not sent one is let through. To
  keep blocking it, return `RegistrationRejected` from
  `SetRegistrationRestorer`.
- Zero fields of `station.ReconnectPolicy` select defaults: `InitialDelay` 1s,
  `MaxDelay` 60s (previously unbounded), `Multiplier` 2 (previously 1), and
  `RandomRange` equal to `InitialDelay`.
- Zero values in `station.Config` select the same defaults as `csms`:
  `CallTimeout` 30s, `MaxPendingCalls` 100, `HandshakeTimeout` 10s. All three
  were previously unbounded, so a `station.Call` without a deadline could
  block forever. ([#8](https://github.com/seanlee0923/ocpp/issues/8))

## [0.4.0] - 2026-12-01

### Added

- Added `protocol.DecodePayload[T]`, which applies the same schema validation
  and decoding as the typed handlers, including integers with a zero
  fractional part, wherever a raw payload is received, such as in router
  middleware or a raw `Handler`. Until now that meant calling
  `json.Unmarshal` on a generated type, which skipped schema validation and
  failed on such integers.

### Fixed

- `csms` no longer answers `FormatViolation` for integers written with a zero
  fractional part, such as `20000.0` or `2e4`
  ([#2](https://github.com/seanlee0923/ocpp/issues/2)). The OCPP 2.x schemas
  are JSON Schema draft-06, where these values are integers, and schema
  validation already accepted them, but `encoding/json` only decodes a plain
  integer literal into the generated types' `int` fields, so validation and
  decoding disagreed. `csms.Handle`/`HandleSend`/`HandleAfter`/`Call` and
  `station.Handle`/`Call` now decode such values into `int`. Payloads using
  plain integer literals take the same path as before at no extra cost, and
  the generated types and public API are unchanged. The same rule applies to
  OCPP 1.6 payloads.
- Go toolchain bumped to 1.26.11 to address 11 standard library
  vulnerabilities in `net/http`, `crypto/tls`, `crypto/x509`, `net/textproto`
  and `encoding/asn1` (`GO-2026-6859` and others)

## [0.3.0] - 2026-08-13

### Added

- Added `PingInterval` and `PongTimeout` to `station.Config`. Keepalive was
  configurable on the `csms` side only; `station` never even set a read
  deadline, leaving a client with no way to detect a CSMS that does not ping
  or one that went half-open. `PingInterval` makes the station originate
  WebSocket pings, and `PongTimeout` closes the connection with the new
  `station.ErrPongTimeout` sentinel — feeding the existing `ReconnectPolicy`
  — when the CSMS sends no frame at all for that long. Both default to 0
  (disabled), so existing behavior is unchanged; setting both requires
  `PongTimeout > PingInterval`, mirroring the same check in `csms`. Unlike
  `csms`, whose read deadline is extended by pongs only, `PongTimeout` is
  reset by any inbound frame (OCPP message, ping, or pong), so it measures
  "the CSMS has gone quiet" and is usable without `PingInterval`. A
  WebSocket ping is not an OCPP Heartbeat and does not satisfy a CSMS's
  OCPP-level idle timeout (including `csms.Config.IdleTimeout`, which does
  not count pongs as activity) — now documented in the README and sessions
  docs in both languages.

### Fixed

- `csms.Call`/`station.Call` returned a raw net error
  (`writev tcp ...: i/o timeout`) for a write that failed because the caller's
  ctx deadline expired. Whenever ctx's deadline is sooner than `WriteTimeout`,
  that deadline *is* the socket write deadline, so a timeout from it is
  precisely the caller's deadline expiring — yet
  `errors.Is(err, context.DeadlineExceeded)` was false. The outbound-call
  metric already classified it from `classifyContextOutcome(callCtx.Err())` and
  reported `MetricOutboundCallTimeout`, so the error and the metric described
  the same event differently. A failed write whose context has ended is now
  wrapped in that context's error, with the transport detail kept in the
  message. Consulting `ctx.Err()` alone is not enough: the socket deadline and
  ctx's timer are armed for the same instant and the socket routinely wins by
  microseconds, leaving `ctx.Err()` nil at that moment — so where the deadline
  came from is tracked as well. This mismatch was intermittently breaking CI
  (`TestOutboundCallTimeoutEmitsMetric` failing under the coverage job's load).

## [0.2.1] - 2026-07-30

### Added

- Added a `Header http.Header` field to `AuthenticationRequest` and
  `HandshakeAttempt`, exposing the WebSocket upgrade request's headers as-is.
  Behind a reverse proxy or Ingress controller, `RemoteAddr` is always the
  proxy's own address, so resolving the real client address from
  `X-Forwarded-For` or similar — under whatever trusted-proxy policy fits the
  deployment — required access to the headers (#1). The library still does
  not interpret `X-Forwarded-For` or any similar header itself: deciding
  which proxies to trust is left to the `Authenticator`/`HandshakeLimiter`
  implementation.

## [0.2.0] - 2026-07-23

### Added

- Opt-in `csms.Metrics`/`csms.MetricsFunc` hook — observes session connect/
  disconnect, inbound CALL/SEND, and each stage of outbound `csms.Call`
  (sent, completed, failed, timed out, canceled, rejected because
  `MaxPendingCalls` was reached), carrying identity, OCPP version, message
  type, Action, elapsed time, and error code. A panicking implementation
  never affects the protocol server, matching `Logger`. `Record` is
  dispatched by a fixed pool of worker goroutines per `Server`, shared
  through a queue, so it never blocks the caller — a slow or hung
  implementation never delays handler processing or an outbound
  `csms.Call`'s cancellation responsiveness (in exchange, `Record` must be
  concurrency-safe, is not strictly ordered, and events are dropped once the
  queue is full). `Server.Shutdown` stops these workers too. `Record` always receives
  `context.Background()` — propagating the originating context would let a
  Metrics implementation that defensively no-ops on an already-canceled ctx
  silently drop exactly the events that report a timeout, cancellation, or
  shutdown. Configuring `Config.Metrics` adds roughly +6% to an inbound CALL
  round trip and +13% to an outbound `csms.Call` round trip (no overhead if
  left unset; see README for measured benchmarks).
- `Server.Snapshot()`/`ServerSnapshot` and `Server.Healthy()` — a server
  status API exposing active session count, per-session status, and
  shutdown state. No HTTP endpoint shape is imposed.
- Added the [`examples/metrics-hook`](examples/metrics-hook) example.
- Documented the cardinality risk of `MetricEvent.Identity` in its doc
  comment and added the [`examples/prometheus-hook`](examples/prometheus-hook)
  example. No official Prometheus adapter package is shipped — whether
  identity-scoped labels are safe depends on deployment size, a call the
  library cannot make correctly for every user. The example deliberately
  excludes `identity` from its labels.
- Added the [`examples/otel-hook`](examples/otel-hook) example. OpenTelemetry
  tracing also needs no dedicated hook: verified that `csms.Router`
  middleware (inbound) and the caller's own `ctx` (outbound `csms.Call`) are
  enough, including confirming end-to-end that an inbound handler span and
  an outbound `Call` span started inside it form a correct parent-child
  relationship. Unlike `MetricEvent.Identity`, a span attribute does not
  create a persistent time series per value, so attaching identity is safe.
- Added GoDoc, CI, and Codecov badges to the README. CI now measures coverage
  with `go test -coverpkg=./... -coverprofile=coverage.out ./...` and uploads
  it to Codecov (`fail_ci_if_error: false`, so CI itself doesn't fail before
  the Codecov account is connected). `codecov.yml` excludes the 365 generated
  types (`v16`/`v201`/`v21`) and `examples/` from the reported coverage, so
  the badge reflects real logic coverage rather than being dragged down by
  generated code and non-tested example programs.
- Added a `lint` job to CI (`golangci-lint`, default linter set). Go Report
  Card was sunset as a service on 2026-07-01 (an external event, not
  repo-specific), so its README badge was removed and replaced with
  golangci-lint. `defer conn.Close()`-style patterns in test files are
  excluded from `errcheck` via `.golangci.yml`.
- `station` package — a real OCPP-J Charging Station client with
  reconnect/backoff. Offers typed outbound `station.Call` and typed inbound
  `station.Handle` over the same generated v16/v201/v21 types, the same way
  `csms.Call`/`csms.Handle` do. Handlers registered via `station.Handle`
  survive reconnects; a pending Call on a connection that drops fails
  immediately (no offline queueing). Basic Auth/TLS (including mTLS) are
  configured via `Config.BasicAuth`/`Config.TLSConfig`. Running many
  chargers is the caller's responsibility (keep your own
  `map[string]*station.Station`) — this package only owns protocol/session
  mechanics. Added the [`examples/station-client`](examples/station-client)
  example.
- Linked [`ocpp-schema-gen`](https://github.com/seanlee0923/ocpp-schema-gen),
  a from-scratch generator, from the README's "OCA Schema source" section,
  so anyone can independently re-verify that `ocpp`'s 365 generated types
  actually match the official OCA JSON Schema.
- Documented, across `docs/handlers.md`, `docs/sessions.md`,
  `docs/security.md`, and the README, the contract that "`ctx` cancellation
  is a signal, not a forced termination, and handlers/hooks must return
  promptly." Spells out exactly how far the impact reaches when
  `OnConnect`/`OnDisconnect`/`OnDuplicateSession`,
  `Authenticator`/`HandshakeLimiter`, or `Metrics.Record` each hang.
- `Router.HandleAfter` and generic `csms.HandleAfter[Request, Confirmation]`
  — post-response callbacks that run only after a successful CALLRESULT has
  actually been written to the WebSocket. Multiple callbacks may be
  registered for the same `version + action` and run in registration order.
  Each receives a fresh context bound to the session and `Config.CallTimeout`;
  an error or panic is isolated as `LogCallAfterFailed`
  (`after_handler_error`/`after_handler_panic`) without stopping later
  callbacks. Since the response was already sent, an After failure cannot be
  converted to a CALLERROR, and After does not run when the main handler
  fails or the response write fails. After callbacks run synchronously and
  sequentially in the same goroutine that ran the main handler, continuing to
  occupy one `MaxConcurrentHandlers` slot for that session, and each callback
  gets its own fresh `CallTimeout` budget — so chaining several blocking
  outbound CALLs inside one or more callbacks can accumulate timeouts well
  past a single `CallTimeout`. Documented this in `docs/handlers.md` and
  `docs/production.md`: give each CALL a short individual deadline and keep
  callback/CALL counts small; send long work to an application-owned bounded
  worker queue.
- OCPP 1.6 profile: `HandleBootNotificationAfter` (a typed After callback
  that runs once the BootNotificationConfirmation has been written) and the
  `CallChangeConfiguration`/`CallGetConfiguration` outbound convenience
  calls, both gated behind an accepted BootNotification like the other
  `Call<Action>` methods.

### Fixed

- Fixed the Station connection ordering so a synchronous `station.Call` from
  `Config.OnConnect` can receive its response after the read loop starts.
- Updated Metrics GoDoc and production documentation that still described the
  fixed worker pool as one goroutine per event.
- Moved `LogSessionConnected`/`MetricSessionConnected` recording earlier,
  before the read loop starts and before `Config.OnConnect` runs. Previously,
  a Charging Station writing a frame immediately after the upgrade, or an
  `OnConnect` callback using a blocking `csms.Call` (both supported
  patterns), could produce another event before the connected event.
- Outbound `csms.Call` now classifies a send failure caused by an
  already-expired context as `MetricOutboundCallTimeout`/
  `MetricOutboundCallCanceled` instead of `MetricOutboundCallFailed`.
- Remote CALLERROR error-code extraction now uses `errors.As` instead of a
  raw type assertion, so it stays correct if the error is ever wrapped.
- Removed an unused function (`hasSupportedSubprotocol`) surfaced while
  adopting `golangci-lint`, and split an unintentionally identical `||`
  condition in `TestIPRateLimiter` into two separate assertions (the
  behavior itself was already correct).
- Guarded `csms.Call[Request, *Confirmation]` against a pointer-typed
  confirmation type argument, which used to panic; it is now a
  registration-time error (`isNilType` guard).
- Fixed `Router` not distinguishing between handlers registered for CALL vs.
  SEND — a Charging Station sending the wrong message type for an action
  could leave a CALL permanently unanswered, or silently discard a computed
  confirmation.
- A CALL handler's confirmation failing to encode used to close the
  connection silently with no response; it now sends an `InternalError`
  CALLERROR.
- Bounded the JSON pre-validator's recursion depth (64), preventing stack
  exhaustion from a deeply nested payload.
- Bounded inbound handler execution time to `Config.CallTimeout` — previously
  it was only canceled when the session closed or the server shut down.
- Capped the number of clients `IPRateLimiter` tracks (1024), evicting the
  oldest entry once the cap is reached — previously an unbounded number of
  distinct IPs attempting to connect grew memory without limit.
- Fixed the shutdown cause being recorded as a generic error instead of the
  real one when connection activation lost a race, and fixed the disconnect
  reason being read from `readLoop`'s raw error instead of the first cause
  actually recorded (`Session.Err()`).
- Fixed the read loop blocking whenever the handler concurrency slots were
  full; admission is now non-blocking (`pendingSlots`) and rejects the CALL
  immediately once full (`ErrHandlerQueueFull`).
- Switched `station.dispatch` from spawning an unbounded goroutine per
  inbound CALL to the same bounded pending queue csms uses.
- Applied a real socket write deadline to `station`'s outbound sends
  (`Config.WriteTimeout`, default 10s) — previously a `ctx` timeout alone
  could not unblock an already-blocked write.
- `station` now normalizes a handler-returned `CallError` before sending it
  (filling empty fields, enforcing length limits) and bounds handler
  execution time to `Config.CallTimeout`.
- Fixed `station.Server.Shutdown` not waiting for metric dispatch workers to
  exit before returning.
- `station` now rejects non-text WebSocket frames (e.g. binary) — OCPP-J
  only allows text frames.
- `station` now disconnects on an unparseable frame instead of silently
  ignoring it and continuing to read, matching csms's behavior.
- Added `Version.Valid()` and `ReconnectPolicy.Multiplier` NaN/Inf checks to
  `station.New`'s config validation.

### Changed

- Moved the Prometheus and OpenTelemetry examples into a separate `examples`
  Go module so core consumers do not inherit example-only dependencies. CI
  builds and tests both modules.
- Consolidated CALLERROR code derivation, previously scattered per OCPP
  version, into shared helpers (no behavior change, easier to maintain).
- Changed `Metrics.Record` dispatch from spawning a goroutine per event to a
  fixed worker pool per `Server` consuming a shared queue (the Added entry
  above reflects the updated description). Externally observable behavior
  is unchanged.

## [0.1.0] - 2026-07-18

Initial public release. A Go library providing an OCPP-J CSMS WebSocket
server built on [gorilla/websocket](https://github.com/gorilla/websocket),
supporting OCPP 1.6, 2.0.1 Edition 4, and 2.1 Edition 2 on a single transport
layer.

### Added

- Common OCPP-J framing (CALL/CALLRESULT/CALLERROR, OCPP 2.1 SEND), a
  WebSocket CSMS server, and session lifecycle (ping/pong, idle timeout,
  graceful shutdown, duplicate-session policy)
- 365 generated Go types from the official OCA JSON Schemas (OCPP 1.6
  request/confirmation 28/28, 2.0.1 64/64, 2.1 91/90) with pure-Go validation
  and no external validator dependency
- OCPP 1.6 Core Profile: BootNotification/Heartbeat/StatusNotification/
  Authorize/StartTransaction/MeterValues/StopTransaction/DataTransfer and
  outbound control (Reset, etc.)
- OCPP 2.0.1 Edition 4 Core Profile: BootNotification/TransactionEvent/
  MeterValues/NotifyReport and outbound control (GetVariables,
  RequestStartTransaction, etc.)
- OCPP 2.1 Edition 2 Core Profile and extension groups: smart charging /
  energy transfer, priority charging & dynamic schedule, DER control,
  tariff/cost/payment, battery swap, periodic event streams (SEND),
  certificate/PKI, firmware update
- Security Profile 0 (Unsecured) / 1 (Basic Auth) / 2 (TLS + Basic Auth) / 3
  (TLS + mTLS), with a pluggable `Authenticator`, `HandshakeLimiter`, and a
  concurrency-safe built-in `IPRateLimiter`
- A library-neutral structured logger hook that excludes payloads,
  credentials, certificates, and idTokens
- Hot-path benchmarks (frame encode/decode, schema validation, Router
  dispatch, full WebSocket loopback round trip) and a 30-minute race soak
  test harness
- GitHub Actions CI (`gofmt`, `go vet`, `go build`, `go test`,
  `go test -race`, `govulncheck`)
- 11 detailed docs in Korean plus English translations (`docs/en/`), and
  runnable examples
- MIT license

### Fixed

- `customData` vendor extension fields on OCPP 2.0.1/2.1 types being silently
  dropped on marshal/unmarshal (introduced `internal/customdata`)
- 4 direction errors in OCPP 2.1 wrappers (NotifyAllowedEnergyTransfer,
  GetTariffs, NotifyWebPaymentStarted, GetCertificateChainStatus)
- Full Handle/Call direction audit across OCPP 1.6/2.0.1/2.1 wrappers, and
  version-aware CALLERROR code classification (OCPP 1.6
  `FormationViolation`/`OccurenceConstraintViolation` vs 2.x
  `FormatViolation`/`OccurrenceConstraintViolation`)
- A WebSocket session-registration race in tests that only surfaced under
  `-race` on GitHub Actions Linux runners
- Go toolchain bumped to 1.26.5 to address a `crypto/tls` Encrypted Client
  Hello CVE (`GO-2026-5856`)
- Missing `-timeout` flag in the documented soak test command

### Changed

- Internal implementation of the 45 `Call<Action>` methods across
  `profiles/ocpp16|ocpp201|ocpp21` was consolidated into a shared generic
  helper (`callBooted`). Public method names, signatures, and behavior are
  unchanged.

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
