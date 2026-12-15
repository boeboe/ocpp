package station

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"net"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/seanlee0923/ocpp/internal/rpcerror"
	"github.com/seanlee0923/ocpp/protocol"
)

const defaultMaxConcurrentHandlers = 16
const defaultWriteTimeout = 10 * time.Second
const defaultReadLimit = 1 << 20 // 1MB, matching csms.Config.ReadLimit's default

// These match the corresponding csms.Config defaults.
const (
	defaultCallTimeout      = 30 * time.Second
	defaultMaxPendingCalls  = 100
	defaultHandshakeTimeout = 10 * time.Second
	defaultPingInterval     = 30 * time.Second
	defaultPongTimeout      = 90 * time.Second
)

// disconnectHandlerGrace is how long Run waits for a closed connection's
// handlers to return before OnDisconnect and reconnecting, so that they are
// unlikely to overlap with the next connection's. It is short because it
// applies to every disconnect.
const disconnectHandlerGrace = 5 * time.Second

var (
	ErrNotConnected               = errors.New("station: not connected")
	ErrStopped                    = errors.New("station: stopped")
	ErrTooManyPendingCalls        = errors.New("station: too many pending calls")
	ErrDuplicateUniqueID          = errors.New("station: duplicate unique ID")
	ErrUniqueIDGeneration         = errors.New("station: unique ID generation failed")
	ErrPongTimeout                = errors.New("station: WebSocket pong timeout")
	ErrHandlerAlreadyRegistered   = errors.New("station: handler already registered for this action")
	ErrInvalidHandlerRegistration = errors.New("station: invalid handler registration")
	ErrAlreadyRunning             = errors.New("station: Run is already in progress")
	ErrReconnectRequested         = errors.New("station: reconnect requested")
	// ErrInvalidConfiguration is wrapped by the errors of New and of the
	// Station's Set methods.
	ErrInvalidConfiguration = errors.New("station: invalid configuration")
)

// HandshakeError reports that the CSMS answered the WebSocket handshake with
// an HTTP response instead of accepting it. Run returns it, and OnConnectError
// receives it; use errors.As.
type HandshakeError struct {
	StatusCode int         // such as 401 for wrong credentials
	Header     http.Header // the response's, such as Retry-After
	cause      error
}

func (e *HandshakeError) Error() string {
	return fmt.Sprintf("station: CSMS refused the connection: HTTP %d %s", e.StatusCode, http.StatusText(e.StatusCode))
}

func (e *HandshakeError) Unwrap() error { return e.cause }

func invalidConfiguration(format string, args ...any) error {
	return fmt.Errorf("%w: "+format, append([]any{ErrInvalidConfiguration}, args...)...)
}

// ConnectionState is the current state of a Station's connection to its
// configured CSMS.
type ConnectionState uint32

const (
	Disconnected ConnectionState = iota
	Connecting
	Connected
)

func (state ConnectionState) String() string {
	switch state {
	case Connecting:
		return "connecting"
	case Connected:
		return "connected"
	default:
		return "disconnected"
	}
}

// BasicCredentials are sent as an HTTP Basic Auth Authorization header on
// the WebSocket handshake request, matching csms's server-side
// SecurityProfileBasicAuth/SecurityProfileTLSBasicAuth handling.
type BasicCredentials struct {
	Username string
	Password string
}

// ReconnectPolicy configures exponential backoff between reconnect
// attempts. A nil ReconnectPolicy on Config disables automatic reconnect:
// Run returns as soon as the connection drops. Zero fields select the
// defaults, so &ReconnectPolicy{} is a usable policy.
type ReconnectPolicy struct {
	InitialDelay time.Duration // default 1s
	MaxDelay     time.Duration // default 60s, or InitialDelay if that is longer
	Multiplier   float64       // default 2; values below 1 are treated as 1
	// RandomRange is the upper bound of a random duration added to every
	// delay, so that Charging Stations dropped at the same moment (a CSMS
	// restart) do not all reconnect at once. OCPP 2.x requires this.
	// Default: InitialDelay. A negative value disables it.
	RandomRange time.Duration
}

const (
	defaultReconnectInitialDelay = time.Second
	defaultReconnectMaxDelay     = time.Minute
	defaultReconnectMultiplier   = 2
)

func (policy ReconnectPolicy) withDefaults() ReconnectPolicy {
	if policy.InitialDelay == 0 {
		policy.InitialDelay = defaultReconnectInitialDelay
	}
	if policy.MaxDelay == 0 {
		policy.MaxDelay = max(defaultReconnectMaxDelay, policy.InitialDelay)
	}
	switch {
	case policy.Multiplier == 0:
		policy.Multiplier = defaultReconnectMultiplier
	case policy.Multiplier < 1:
		policy.Multiplier = 1
	}
	if policy.RandomRange == 0 {
		policy.RandomRange = policy.InitialDelay
	}
	return policy
}

// delay returns how long to wait before reconnect attempt number attempt
// (from 0). The policy must have its defaults applied.
func (policy ReconnectPolicy) delay(attempt int) time.Duration {
	delay := policy.backoff(attempt)
	if policy.RandomRange > 0 {
		delay += rand.N(policy.RandomRange)
	}
	return delay
}

// backoff is delay without the random part.
func (policy ReconnectPolicy) backoff(attempt int) time.Duration {
	delay := float64(policy.InitialDelay)
	for range attempt {
		if policy.Multiplier == 1 || delay >= float64(policy.MaxDelay) {
			break
		}
		delay *= policy.Multiplier
	}
	if delay >= float64(policy.MaxDelay) {
		return policy.MaxDelay
	}
	return time.Duration(delay)
}

// Config controls a Station. Zero values select the documented default;
// New rejects negative durations/limits.
type Config struct {
	URL             string // base CSMS endpoint; Station appends "/"+Identity
	Identity        string
	Version         protocol.Version
	BasicAuth       *BasicCredentials // nil = no Authorization header
	TLSConfig       *tls.Config       // for a wss:// URL; nil = Go's defaults (set Certificates for mTLS)
	ReconnectPolicy *ReconnectPolicy  // nil = do not auto-reconnect
	// CallTimeout bounds an outbound Call whose ctx has no deadline, and each
	// inbound handler invocation. Default: 30s.
	CallTimeout time.Duration
	// MaxPendingCalls bounds unfinished Calls, including those waiting their
	// turn; further ones fail with ErrTooManyPendingCalls. Default: 100.
	MaxPendingCalls int
	// MaxConcurrentHandlers bounds how many inbound handlers run at once.
	// Default: 16. With 1, messages are handled one at a time in the order
	// they arrived; with more, the order is not guaranteed.
	MaxConcurrentHandlers int
	// MaxQueuedHandlers bounds how many inbound CALLs may be admitted
	// (running or waiting for a free MaxConcurrentHandlers slot) at once.
	// Default: 4x MaxConcurrentHandlers, matching csms.Config.MaxQueuedHandlers.
	// Once full, a further inbound CALL gets an immediate CALLERROR
	// instead of an unbounded number of goroutines piling up waiting for a
	// slot.
	MaxQueuedHandlers int
	HandshakeTimeout  time.Duration // default 10s
	// WriteTimeout bounds each WebSocket write, so a CSMS that stops reading
	// cannot block the Station indefinitely. Default: 10s.
	WriteTimeout time.Duration
	// ReadLimit bounds the size in bytes of a single inbound WebSocket
	// message, matching csms.Config.ReadLimit. Default: 1MB. Without this,
	// a malicious or misbehaving CSMS sending an oversized message could
	// make the Station buffer an unbounded amount of memory reading it.
	ReadLimit int64
	// PingInterval is how often the Station sends a WebSocket ping. Default:
	// 30s. A negative value disables pings.
	//
	// A ping is not an OCPP Heartbeat: a CSMS with an OCPP-level idle timeout,
	// such as csms.Config.IdleTimeout, still needs Heartbeat calls.
	PingInterval time.Duration
	// PongTimeout closes the connection with ErrPongTimeout if nothing at all
	// (pong, ping or message) arrives from the CSMS for this long. Default:
	// 90s. A negative value disables it, leaving a dead connection undetected
	// until TCP notices. It must be greater than PingInterval.
	PongTimeout time.Duration
	// AllowConcurrentCalls lets Call send a CALL while an earlier one on the
	// same connection is unanswered. By default CALLs are sent one at a time,
	// as OCPP-J requires: a further Call waits until the earlier one is
	// answered or gives up, and that wait counts against its ctx deadline.
	// A handler that uses Call before returning its response can therefore
	// stall against a peer that does not answer an outstanding CALL until its
	// own is answered.
	AllowConcurrentCalls bool
	OnConnect            func(*Station)
	// OnConnectError is called when an attempt to connect fails, before any
	// retry. The error is a *HandshakeError if the CSMS refused it.
	OnConnectError func(*Station, error)
	// OnDisconnect is called when a connection ends, with the reason:
	// ErrStopped after Stop, ErrReconnectRequested after Reconnect, Run's
	// ctx.Err() when ctx ends, and otherwise the error that broke it.
	OnDisconnect func(*Station, error)
	// OnCallResultError is called when an OCPP 2.1 CSMS reports with a
	// CALLRESULTERROR that it could not process a CALLRESULT this Station
	// sent. The message's ID is that of the original CALL. It runs like a
	// handler: concurrently with the read loop, within MaxConcurrentHandlers.
	OnCallResultError func(*Station, protocol.CallResultError)
	// OnFrame observes every WebSocket data message, inbound and outbound,
	// with its raw bytes, including inbound ones that fail to parse. It is
	// called synchronously on the path of that message: inbound before it is
	// processed, outbound just before it is written (so a request is always
	// observed before its response). It therefore adds to response times, and
	// anything slow, such as a database write, should be handed to another
	// goroutine. It may be called concurrently and must not use Call.
	OnFrame func(*Station, protocol.Frame)
	// IgnoreInvalidMessages keeps the connection open when a message is not
	// valid OCPP-J (broken JSON, invalid UTF-8, wrong shape), dropping just
	// that message. OCPP 2.x peers are told with an RpcFrameworkError
	// CALLERROR when the message could have been a CALL. By default such a
	// message closes the connection. Use OnFrame to see what was received.
	IgnoreInvalidMessages bool
	UniqueIDGenerator     func() string // default uuid.NewString
	// Logger receives connection and message events. It is called
	// synchronously, so it should not block.
	Logger protocol.Logger
	// Metrics receives measurements. Unlike with a csms.Server it is called
	// synchronously, so it should only aggregate.
	Metrics protocol.Metrics
}

func (config Config) validate() error {
	if err := validateURL(config.URL); err != nil {
		return err
	}
	if config.Identity == "" {
		return invalidConfiguration("Identity is required")
	}
	if config.Version == "" {
		return invalidConfiguration("Version is required")
	}
	if !config.Version.Valid() {
		return invalidConfiguration("unsupported OCPP version %q", config.Version)
	}
	if config.CallTimeout < 0 {
		return invalidConfiguration("CallTimeout must not be negative")
	}
	if config.MaxPendingCalls < 0 {
		return invalidConfiguration("MaxPendingCalls must not be negative")
	}
	if config.MaxConcurrentHandlers < 0 {
		return invalidConfiguration("MaxConcurrentHandlers must not be negative")
	}
	if config.MaxQueuedHandlers < 0 {
		return invalidConfiguration("MaxQueuedHandlers must not be negative")
	}
	if config.HandshakeTimeout < 0 {
		return invalidConfiguration("HandshakeTimeout must not be negative")
	}
	if config.WriteTimeout < 0 {
		return invalidConfiguration("WriteTimeout must not be negative")
	}
	if config.ReadLimit < 0 {
		return invalidConfiguration("ReadLimit must not be negative")
	}
	if _, _, err := keepalive(config.PingInterval, config.PongTimeout); err != nil {
		return err
	}
	if config.ReconnectPolicy != nil {
		if config.ReconnectPolicy.InitialDelay < 0 || config.ReconnectPolicy.MaxDelay < 0 {
			return invalidConfiguration("ReconnectPolicy delays must not be negative")
		}
		if multiplier := config.ReconnectPolicy.Multiplier; math.IsNaN(multiplier) || math.IsInf(multiplier, 0) {
			return invalidConfiguration("ReconnectPolicy.Multiplier must not be NaN or infinite")
		}
	}
	return nil
}

type callOutcome struct {
	payload json.RawMessage
	err     error
}

// RemoteCallError is a CALLERROR returned by the CSMS in response to a
// Station-initiated Call.
type RemoteCallError = protocol.RemoteError

// CallError lets a Handle handler control the CALLERROR's code and
// description precisely, instead of the default "InternalError" wrapping
// any other returned error.
type CallError = protocol.HandlerError

// normalizeCallError makes a handler-returned *CallError's fields safe to
// encode as a wire CALLERROR before ever attempting to send it, mirroring
// how csms's handleCall validates/truncates a handler-returned CallError.
// Without this, a handler that returns an invalid code, an overlong
// description, or Details that isn't a JSON object makes protocol.Encode
// fail, and the CSMS would be left with no response at all.
func normalizeCallError(version protocol.Version, callError *CallError) protocol.CallError {
	code := callError.Code
	if !validCallErrorCode(version, code) {
		code = protocol.InternalError
	}
	value := callError.Details
	// A []byte holds JSON; json.Marshal would encode it as base64.
	if encoded, ok := value.([]byte); ok {
		value = json.RawMessage(encoded)
	}
	details := json.RawMessage(`{}`)
	if raw, err := json.Marshal(value); err == nil {
		var object map[string]json.RawMessage
		if json.Unmarshal(raw, &object) == nil && object != nil {
			details = raw
		}
	}
	return protocol.CallError{
		Code:        code,
		Description: truncateRunes(callError.Description, protocol.MaxErrorDescriptionLength),
		Details:     details,
	}
}

func validCallErrorCode(version protocol.Version, code protocol.ErrorCode) bool {
	switch code {
	case protocol.NotImplemented, protocol.NotSupported, protocol.InternalError, protocol.ProtocolError,
		protocol.SecurityError, protocol.PropertyConstraintViolation, protocol.TypeConstraintViolation, protocol.GenericError:
		return true
	}
	if version == protocol.OCPP16 {
		return code == protocol.FormationViolation || code == protocol.OccurenceConstraintViolation
	}
	return code == protocol.FormatViolation || code == protocol.OccurrenceConstraintViolation ||
		code == protocol.MessageTypeNotSupported || code == protocol.RpcFrameworkError //nolint:staticcheck // a handler may still return it
}

func truncateRunes(value string, limit int) string {
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}
	return string(runes[:limit])
}

// stationConn is the state of one underlying WebSocket connection. A fresh
// stationConn replaces the old one on every reconnect; pending calls do not
// survive a reconnect, matching how csms.Session.closeWithError cancels
// pending calls on close. ctx is canceled when the connection closes, so
// inbound-CALL handlers (which run with ctx, not context.Background()) can
// observe disconnection instead of running indefinitely, matching how
// csms.Session runs handlers with its own session-scoped context.
type stationConn struct {
	conn         *websocket.Conn
	ctx          context.Context
	cancel       context.CancelFunc
	writeMu      sync.Mutex
	callSlot     chan struct{} // nil when concurrent CALLs are allowed
	onFrame      func(protocol.Frame)
	writeTimeout time.Duration
	pongTimeout  time.Duration
	pendingMu    sync.Mutex
	pending      map[string]chan callOutcome
	closed       chan struct{}
	closeOnce    sync.Once
	cause        error // why it was closed; read only after close returns
	handlerWG    sync.WaitGroup
	inFlight     atomic.Int32 // handlers admitted and not yet finished
	pingInterval time.Duration
	// lastHandler is closed when the most recently admitted handler finishes.
	// Only the read loop touches it.
	lastHandler chan struct{}
}

// newStationConn derives conn's ctx from parent (Run's ctx), not
// context.Background(): handler invocations should inherit any values the
// caller attached to Run's ctx, and observe the caller canceling Run
// directly rather than only through runConnection's watcher goroutine
// forcing the socket closed.
func newStationConn(parent context.Context, conn *websocket.Conn, writeTimeout, pongTimeout time.Duration) *stationConn {
	ctx, cancel := context.WithCancel(parent)
	c := &stationConn{
		conn: conn, ctx: ctx, cancel: cancel,
		writeTimeout: writeTimeout, pongTimeout: pongTimeout,
		pending: make(map[string]chan callOutcome), closed: make(chan struct{}),
	}
	if pongTimeout > 0 {
		// Ignored deliberately, matching how csms.Server arms its own first
		// read deadline: the only way this fails is an underlying
		// connection that is already broken, in which case readLoop's very
		// first ReadMessage fails with the same cause and Run handles it as
		// an ordinary connection failure. There is no separate recovery to
		// do here, and newStationConn has no error to return.
		_ = c.touchReadDeadline()
		conn.SetPongHandler(func(string) error { return c.touchReadDeadline() })
		// Overriding the ping handler replaces gorilla's default one, which
		// is what actually answers the CSMS's pings — so this has to send
		// the pong itself, or the CSMS would see the Station stop replying
		// the moment PongTimeout is enabled. Matching gorilla's default, a
		// closed connection or a temporary write failure is not treated as
		// fatal to the read loop.
		conn.SetPingHandler(func(data string) error {
			_ = c.touchReadDeadline()
			deadline := time.Now().Add(writeTimeout)
			if writeTimeout <= 0 {
				deadline = time.Now().Add(defaultWriteTimeout)
			}
			err := conn.WriteControl(websocket.PongMessage, []byte(data), deadline)
			if errors.Is(err, websocket.ErrCloseSent) {
				return nil
			}
			var netErr net.Error
			if errors.As(err, &netErr) && netErr.Timeout() {
				return nil
			}
			return err
		})
	}
	return c
}

// touchReadDeadline pushes the read deadline out by a full pongTimeout,
// marking the CSMS as alive. Only ever called from the read goroutine —
// from readLoop itself, or from the ping/pong handlers gorilla invokes
// inside a read call — so it needs no synchronization with the writer.
func (c *stationConn) touchReadDeadline() error {
	if c.pongTimeout <= 0 {
		return nil
	}
	return c.conn.SetReadDeadline(time.Now().Add(c.pongTimeout))
}

// pingLoop originates a WebSocket ping every interval until the connection
// closes, mirroring csms.Session.pingLoop. A failed ping means the
// connection is gone, so it closes the connection, which unblocks readLoop
// and lets Run's reconnect logic take over.
func (c *stationConn) pingLoop(interval time.Duration) {
	if interval <= 0 {
		return
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			deadline := time.Now().Add(c.writeTimeout)
			if c.writeTimeout <= 0 {
				deadline = time.Now().Add(defaultWriteTimeout)
			}
			if err := c.conn.WriteControl(websocket.PingMessage, nil, deadline); err != nil {
				c.close(err)
				return
			}
		case <-c.closed:
			return
		}
	}
}

func (c *stationConn) close(cause error) {
	c.closeOnce.Do(func() {
		c.cause = cause
		close(c.closed)
		c.cancel()
		c.pendingMu.Lock()
		pending := c.pending
		c.pending = nil
		c.pendingMu.Unlock()
		for _, response := range pending {
			response <- callOutcome{err: cause}
		}
		c.sendCloseFrame(cause)
		_ = c.conn.Close()
	})
}

// closeFrameTimeout bounds the wait to write a close frame behind a stalled
// write. It is much shorter than the write timeout because Stop waits for it.
const closeFrameTimeout = time.Second

// sendCloseFrame tells the CSMS why the Station is ending the connection, so
// it can tell that apart from a broken link. Nothing is sent when the
// connection failed by itself. Best effort: the connection is closed whether
// or not the frame gets through.
func (c *stationConn) sendCloseFrame(cause error) {
	var code int
	var reason string
	switch {
	case errors.Is(cause, ErrStopped), errors.Is(cause, context.Canceled), errors.Is(cause, context.DeadlineExceeded):
		code, reason = websocket.CloseNormalClosure, "station stopped"
	case errors.Is(cause, ErrReconnectRequested):
		code, reason = websocket.CloseNormalClosure, "reconnecting"
	case errors.Is(cause, protocol.ErrInvalidMessage):
		code, reason = websocket.CloseProtocolError, "invalid OCPP message"
	default:
		return
	}
	timeout := closeFrameTimeout
	if c.writeTimeout > 0 && c.writeTimeout < timeout {
		timeout = c.writeTimeout
	}
	_ = c.conn.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(code, reason), time.Now().Add(timeout))
}

// waitHandlers blocks until every dispatch-spawned handler goroutine for
// this connection has exited, or ctx expires first — mirroring
// csms.Session.waitHandlers.
func (c *stationConn) waitHandlers(ctx context.Context) error {
	done := make(chan struct{})
	go func() {
		c.handlerWG.Wait()
		close(done)
	}()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (c *stationConn) registerCall(id string, maxPending int) (<-chan callOutcome, error) {
	c.pendingMu.Lock()
	defer c.pendingMu.Unlock()
	select {
	case <-c.closed:
		return nil, ErrNotConnected
	default:
	}
	if maxPending > 0 && len(c.pending) >= maxPending {
		return nil, ErrTooManyPendingCalls
	}
	if _, exists := c.pending[id]; exists {
		return nil, fmt.Errorf("%w %q", ErrDuplicateUniqueID, id)
	}
	response := make(chan callOutcome, 1)
	c.pending[id] = response
	return response, nil
}

func (c *stationConn) unregisterCall(id string) {
	c.pendingMu.Lock()
	if c.pending != nil {
		delete(c.pending, id)
	}
	c.pendingMu.Unlock()
}

// acquireCallSlot waits for this connection's turn to have a CALL in flight,
// mirroring csms.Session.acquireCallSlot.
func (c *stationConn) acquireCallSlot(ctx context.Context) (func(), error) {
	if c.callSlot == nil {
		return func() {}, nil
	}
	select {
	case c.callSlot <- struct{}{}:
		return func() { <-c.callSlot }, nil
	case <-ctx.Done():
		return nil, fmt.Errorf("station: waiting for the previous CALL: %w", ctx.Err())
	case <-c.closed:
		return nil, ErrNotConnected
	}
}

func (c *stationConn) resolve(message protocol.Message) {
	c.pendingMu.Lock()
	var response chan callOutcome
	var ok bool
	if c.pending != nil {
		response, ok = c.pending[message.UniqueID()]
		if ok {
			delete(c.pending, message.UniqueID())
		}
	}
	c.pendingMu.Unlock()
	if !ok {
		return
	}
	switch value := message.(type) {
	case protocol.CallResult:
		response <- callOutcome{payload: value.Payload}
	case protocol.CallError:
		response <- callOutcome{err: &RemoteCallError{Code: value.Code, Description: value.Description, Details: value.Details}}
	default:
		response <- callOutcome{err: fmt.Errorf("station: unexpected response type %d", message.Type())}
	}
}

func (c *stationConn) observeFrame(direction protocol.FrameDirection, data []byte) {
	if c.onFrame != nil {
		c.onFrame(protocol.Frame{Direction: direction, Data: data})
	}
}

// send writes message to the wire, bounding the actual WriteMessage call
// via SetWriteDeadline (ctx's deadline if it has one and it's sooner, else
// c.writeTimeout) — matching csms.Session.send. A context deadline alone
// does nothing to bound a blocking WriteMessage call; this is the real
// socket-level deadline that does, so a stalled write (e.g. the CSMS not
// reading) can't block ctx's caller indefinitely regardless of what
// deadline ctx carries.
func (c *stationConn) send(ctx context.Context, message protocol.Message) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	data, err := protocol.Encode(message)
	if err != nil {
		return err
	}
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	select {
	case <-c.closed:
		return ErrNotConnected
	default:
	}
	// Before the deadline is set, so a slow hook does not eat into it.
	c.observeFrame(protocol.FrameOutbound, data)
	deadline, hasDeadline := ctx.Deadline()
	// The hook may have used up the time ctx had left. Writing with a deadline
	// already past would time out, and a timed-out write is permanent.
	if hasDeadline && !time.Now().Before(deadline) {
		return context.DeadlineExceeded
	}
	// Whether the deadline actually handed to the socket is ctx's own, which
	// decides how to report a timeout from it below.
	deadlineFromCtx := hasDeadline
	if c.writeTimeout > 0 {
		configured := time.Now().Add(c.writeTimeout)
		if !hasDeadline || configured.Before(deadline) {
			deadline, hasDeadline = configured, true
			deadlineFromCtx = false
		}
	}
	if hasDeadline {
		if err := c.conn.SetWriteDeadline(deadline); err != nil {
			return err
		}
	} else {
		_ = c.conn.SetWriteDeadline(time.Time{})
	}
	if err := c.conn.WriteMessage(websocket.TextMessage, data); err != nil {
		// Mirrors csms.Session.send: a deadline taken from ctx expiring
		// mid-write surfaces as a plain net timeout, so report the
		// context's own error and keep the transport detail in the message.
		// Without this, a caller's errors.Is(err, context.DeadlineExceeded)
		// is false for exactly their own deadline expiring.
		result := ctxWriteError(ctx, deadlineFromCtx, err)
		// gorilla/websocket fails every write after a failed one, so close the
		// connection and let ReconnectPolicy replace it.
		c.close(fmt.Errorf("%w: write failed: %v", ErrNotConnected, err))
		return result
	}
	return nil
}

// ctxWriteError maps a failed write back onto the caller's context when the
// context is what ended it.
//
// ctx.Err() alone is not enough: when the socket deadline came from ctx
// (deadlineFromCtx), the socket can time out just before ctx's own timer
// fires, while ctx.Err() is still nil.
func ctxWriteError(ctx context.Context, deadlineFromCtx bool, err error) error {
	if ctxErr := ctx.Err(); ctxErr != nil {
		return fmt.Errorf("%w: %v", ctxErr, err)
	}
	var netErr net.Error
	if deadlineFromCtx && errors.As(err, &netErr) && netErr.Timeout() {
		return fmt.Errorf("%w: %v", context.DeadlineExceeded, err)
	}
	return err
}

// Station is a long-lived, reconnecting OCPP-J Charging Station client.
// Construct with New, then drive its connect/reconnect loop with Run
// (typically in its own goroutine). Handlers registered via Handle survive
// reconnects and restarts; pending outbound Calls do not. The URL,
// credentials, TLS configuration and keepalive can be changed with the Set
// methods; everything else in Config is fixed.
type Station struct {
	config       Config
	uniqueIDGen  func() string
	writeTimeout time.Duration
	readLimit    int64
	settingsMu   sync.Mutex
	settings     dialSettings
	handlersMu   sync.RWMutex
	handlers     map[string]func(context.Context, json.RawMessage) (json.RawMessage, error)
	handlerSlots chan struct{}
	pendingSlots chan struct{}
	connMu       sync.RWMutex
	conn         *stationConn
	state        atomic.Uint32

	runMu  sync.Mutex
	stopCh chan struct{} // closed by Stop; replaced by Reset
	active *activeRun    // nil unless Run is in progress

	reconnectRequests atomic.Uint64
	wake              chan struct{} // ends a retry delay early
}

// New validates config and returns an unconnected Station. Call Run to
// start connecting.
func New(config Config) (*Station, error) {
	if err := config.validate(); err != nil {
		return nil, err
	}
	generator := config.UniqueIDGenerator
	if generator == nil {
		generator = uuid.NewString
	}
	maxConcurrentHandlers := config.MaxConcurrentHandlers
	if maxConcurrentHandlers == 0 {
		maxConcurrentHandlers = defaultMaxConcurrentHandlers
	}
	maxQueuedHandlers := config.MaxQueuedHandlers
	if maxQueuedHandlers == 0 {
		maxQueuedHandlers = 4 * maxConcurrentHandlers
	}
	writeTimeout := config.WriteTimeout
	if writeTimeout == 0 {
		writeTimeout = defaultWriteTimeout
	}
	readLimit := config.ReadLimit
	if readLimit == 0 {
		readLimit = defaultReadLimit
	}
	if config.CallTimeout == 0 {
		config.CallTimeout = defaultCallTimeout
	}
	if config.MaxPendingCalls == 0 {
		config.MaxPendingCalls = defaultMaxPendingCalls
	}
	if config.HandshakeTimeout == 0 {
		config.HandshakeTimeout = defaultHandshakeTimeout
	}
	if config.ReconnectPolicy != nil {
		// A copy, so the caller's struct is neither modified nor read later.
		policy := config.ReconnectPolicy.withDefaults()
		config.ReconnectPolicy = &policy
	}
	// validate has already rejected an invalid pair.
	pingInterval, pongTimeout, _ := keepalive(config.PingInterval, config.PongTimeout)
	return &Station{
		config:       config,
		uniqueIDGen:  generator,
		writeTimeout: writeTimeout,
		readLimit:    readLimit,
		settings: dialSettings{
			url: config.URL, basicAuth: config.BasicAuth, tlsConfig: config.TLSConfig,
			pingInterval: pingInterval, pongTimeout: pongTimeout,
		},
		handlers:     make(map[string]func(context.Context, json.RawMessage) (json.RawMessage, error)),
		handlerSlots: make(chan struct{}, maxConcurrentHandlers),
		pendingSlots: make(chan struct{}, maxQueuedHandlers),
		stopCh:       make(chan struct{}),
		wake:         make(chan struct{}, 1),
	}, nil
}

func (s *Station) Identity() string          { return s.config.Identity }
func (s *Station) Version() protocol.Version { return s.config.Version }
func (s *Station) State() ConnectionState    { return ConnectionState(s.state.Load()) }

func (s *Station) setState(state ConnectionState) { s.state.Store(uint32(state)) }

func (s *Station) currentConn() (*stationConn, error) {
	s.connMu.RLock()
	conn := s.conn
	s.connMu.RUnlock()
	if conn == nil {
		return nil, ErrNotConnected
	}
	return conn, nil
}

func (s *Station) setConn(conn *stationConn) {
	s.connMu.Lock()
	s.conn = conn
	s.connMu.Unlock()
}

// callOnConnect isolates a panicking OnConnect from the rest of Run's loop.
// Without this, a panic here has nowhere to be recovered (Run is typically
// launched by the caller as `go st.Run(ctx)`, and recover only works within
// the panicking goroutine's own call stack) and crashes the whole process,
// not just this Station — worse than merely leaving state stuck at
// Connected, since setState(Connected) above has already run and nothing
// downstream would otherwise get a chance to correct it.
func (s *Station) callOnConnect() {
	if s.config.OnConnect == nil {
		return
	}
	defer func() { _ = recover() }()
	s.config.OnConnect(s)
}

// callOnConnectError mirrors callOnConnect.
func (s *Station) callOnConnectError(cause error) {
	if s.config.OnConnectError == nil {
		return
	}
	defer func() { _ = recover() }()
	s.config.OnConnectError(s, cause)
}

// callOnDisconnect mirrors callOnConnect for the disconnect hook.
func (s *Station) callOnDisconnect(cause error) {
	if s.config.OnDisconnect == nil {
		return
	}
	defer func() { _ = recover() }()
	s.config.OnDisconnect(s, cause)
}

// Run dials and, if config.ReconnectPolicy is set, keeps reconnecting with
// backoff until ctx is canceled or Stop is called. It blocks; run it in its
// own goroutine, one at a time per Station. Returns ctx.Err(), ErrStopped,
// ErrAlreadyRunning, or the terminal dial/connection error (only when
// ReconnectPolicy is nil).
//
// A new Run may be started while the previous one is ending, for example from
// OnDisconnect with `go`; it waits for the previous one to return.
func (s *Station) Run(ctx context.Context) error {
	run, end, err := s.beginRun(ctx)
	if err != nil {
		return err
	}
	defer end()
	stop := run.stop
	for attempt := 0; ; {
		if stopped, err := stoppedOrDone(ctx, stop); stopped {
			return err
		}

		select {
		case <-s.wake:
		default:
		}
		// A Reconnect after this point wants a connection newer than the one
		// about to be made.
		requests := s.reconnectRequests.Load()
		s.setFinal(run, nil)
		reconnectRequested := func() bool { return s.reconnectRequests.Load() != requests }

		// attemptErr ends up holding whichever error this attempt
		// terminated with — the dial error if dial itself failed, or the
		// read-loop error if a connection was briefly established and then
		// dropped — so the shared "reconnect or return" logic below only
		// needs to look at one variable regardless of which happened.
		s.setState(Connecting)
		started := time.Now()
		conn, attemptErr := s.dial(ctx, stop)
		if attemptErr == nil {
			attempt = 0
			connected := time.Now()
			s.setConn(conn)
			s.setState(Connected)
			if reconnectRequested() {
				go retire(conn)
			}
			s.observeConnected()
			// Start the read loop before OnConnect. A connection hook commonly
			// sends BootNotification synchronously; its CALLRESULT can only be
			// resolved while the read loop is running.
			connectionResult := make(chan error, 1)
			go func() { connectionResult <- s.runConnection(ctx, stop, conn) }()
			s.callOnConnect()

			attemptErr = <-connectionResult
			lasted := time.Since(connected)
			conn.close(attemptErr)
			// If the Station closed it itself, attemptErr is only the read
			// failing afterwards; report why it was closed.
			if errors.Is(conn.cause, ErrReconnectRequested) || errors.Is(conn.cause, ErrStopped) ||
				ctx.Err() != nil && errors.Is(conn.cause, ctx.Err()) {
				attemptErr = conn.cause
			}
			graceCtx, graceCancel := context.WithTimeout(context.Background(), disconnectHandlerGrace)
			_ = conn.waitHandlers(graceCtx)
			graceCancel()
			s.setConn(nil)
			s.setState(Disconnected)
			if s.config.ReconnectPolicy == nil {
				s.setFinal(run, &requests)
			}
			s.observeDisconnected(attemptErr, lasted)
			s.callOnDisconnect(attemptErr)
		} else {
			s.setState(Disconnected)
			// A dial that Stop or ctx interrupted did not fail.
			if stopped, _ := stoppedOrDone(ctx, stop); !stopped {
				if s.config.ReconnectPolicy == nil {
					s.setFinal(run, &requests)
				}
				s.observeConnectFailed(attemptErr, time.Since(started))
				s.callOnConnectError(attemptErr)
			}
		}
		// Also after a failed dial: Stop or ctx interrupting it surfaces as a
		// network error, which is not what ended Run.
		if stopped, err := stoppedOrDone(ctx, stop); stopped {
			return err
		}

		if !reconnectRequested() {
			if s.config.ReconnectPolicy == nil {
				return attemptErr
			}
			if err := s.wait(ctx, stop, s.config.ReconnectPolicy.delay(attempt)); err != nil {
				return err
			}
		}
		if reconnectRequested() {
			attempt = 0
		} else {
			attempt++
		}
	}
}

func stoppedOrDone(ctx context.Context, stop <-chan struct{}) (bool, error) {
	select {
	case <-ctx.Done():
		return true, ctx.Err()
	case <-stop:
		return true, ErrStopped
	default:
		return false, nil
	}
}

// wait blocks for delay or until Reconnect is called, or returns early with
// the reason if ctx is canceled or Stop is called first. A nil return means
// the caller should proceed with another attempt.
func (s *Station) wait(ctx context.Context, stop <-chan struct{}, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-s.wake:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-stop:
		return ErrStopped
	}
}

// dial connects to the CSMS. Stop or ctx must interrupt it, but
// gorilla/websocket's DialContext only honors ctx's deadline during the
// handshake, not cancellation. So dial keeps the raw net.Conn and closes it.
func (s *Station) dial(ctx context.Context, stop <-chan struct{}) (*stationConn, error) {
	settings := s.currentSettings()
	// Canceled by Stop too, to interrupt a TCP connect in progress.
	dialCtx, cancelDial := context.WithCancel(ctx)
	defer cancelDial()
	var mu sync.Mutex
	var rawConn net.Conn
	interrupted := false
	done := make(chan struct{})
	defer close(done)
	go func() {
		select {
		case <-ctx.Done():
		case <-stop:
		case <-done:
			return
		}
		cancelDial()
		mu.Lock()
		defer mu.Unlock()
		interrupted = true
		if rawConn != nil {
			_ = rawConn.Close()
		}
	}()

	dialer := websocket.Dialer{
		Subprotocols:     []string{string(s.config.Version)},
		HandshakeTimeout: s.config.HandshakeTimeout,
		TLSClientConfig:  settings.tlsConfig,
		NetDialContext: func(dialCtx context.Context, network, addr string) (net.Conn, error) {
			conn, err := (&net.Dialer{}).DialContext(dialCtx, network, addr)
			if err != nil {
				return nil, err
			}
			mu.Lock()
			defer mu.Unlock()
			// The interruption may have come before there was anything to close.
			if interrupted {
				_ = conn.Close()
				return nil, net.ErrClosed
			}
			rawConn = conn
			return conn, nil
		},
	}
	header := http.Header{}
	if settings.basicAuth != nil {
		request := &http.Request{Header: header}
		request.SetBasicAuth(settings.basicAuth.Username, settings.basicAuth.Password)
	}
	target := strings.TrimSuffix(settings.url, "/") + "/" + url.PathEscape(s.config.Identity)
	conn, response, err := dialer.DialContext(dialCtx, target, header)
	if err != nil {
		if response != nil && errors.Is(err, websocket.ErrBadHandshake) {
			return nil, &HandshakeError{StatusCode: response.StatusCode, Header: response.Header, cause: err}
		}
		return nil, err
	}
	// RFC 6455 §4.1: fail the connection if the CSMS selected a subprotocol
	// that was not offered. websocket.Dialer does not check.
	if selected := conn.Subprotocol(); selected != "" && selected != string(s.config.Version) {
		_ = conn.Close()
		return nil, fmt.Errorf("station: CSMS selected WebSocket subprotocol %q, not the offered %q", selected, s.config.Version)
	}
	conn.SetReadLimit(s.readLimit)
	connection := newStationConn(ctx, conn, s.writeTimeout, settings.pongTimeout)
	connection.pingInterval = settings.pingInterval
	if onFrame := s.config.OnFrame; onFrame != nil {
		connection.onFrame = func(frame protocol.Frame) {
			defer func() {
				if recover() != nil {
					s.log(protocol.LogRecord{Level: protocol.LogError, Event: protocol.LogFrameHookFailed, Reason: "on_frame_panic"})
				}
			}()
			onFrame(s, frame)
		}
	}
	if !s.config.AllowConcurrentCalls {
		connection.callSlot = make(chan struct{}, 1)
	}
	return connection, nil
}

// runConnection runs the read loop until it exits on its own (connection
// error) or ctx/Stop fires, in which case it forces conn closed so the
// blocking ReadMessage call in readLoop unblocks. Returns the read loop's
// error; callers should still check ctx/stop afterward, since a forced
// close surfaces as a generic network error here, not ctx.Err().
func (s *Station) runConnection(ctx context.Context, stop <-chan struct{}, conn *stationConn) (err error) {
	done := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			conn.close(ctx.Err())
		case <-stop:
			conn.close(ErrStopped)
		case <-done:
		}
	}()
	defer close(done)
	// Tied to this connection, not to the Station: pingLoop exits when the
	// connection closes, and the next reconnect starts a fresh one.
	go conn.pingLoop(conn.pingInterval)
	// Run is typically launched by the caller as `go st.Run(ctx)`, with no
	// recover of its own anywhere up that goroutine's stack — an
	// unrecovered panic in readLoop (ReadMessage, Decode, ...) would crash
	// the whole process instead of just ending this one connection.
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("station: read loop panicked: %v", r)
		}
	}()
	err = s.readLoop(conn)
	return
}

func (s *Station) readLoop(conn *stationConn) error {
	for {
		messageType, data, err := conn.conn.ReadMessage()
		if err != nil {
			// With PongTimeout enabled, an expired read deadline surfaces
			// here as an ordinary net timeout. Naming it ErrPongTimeout
			// (matching csms.Server.readLoop) lets OnDisconnect tell "the
			// CSMS went silent" apart from a socket the CSMS actively
			// closed, which are very different things to alert on.
			var netErr net.Error
			if conn.pongTimeout > 0 && errors.As(err, &netErr) && netErr.Timeout() {
				return fmt.Errorf("%w: %v", ErrPongTimeout, err)
			}
			return err
		}
		if err := conn.touchReadDeadline(); err != nil {
			return err
		}
		conn.observeFrame(protocol.FrameInbound, data)
		if messageType != websocket.TextMessage {
			return fmt.Errorf("OCPP only accepts WebSocket text messages")
		}
		message, err := protocol.DecodeVersion(s.config.Version, data)
		if err != nil {
			// OCPP-J requires ignoring a message type the receiver does not
			// know, without a response, mirroring csms.Server.
			var unsupported *protocol.UnsupportedMessageTypeError
			if errors.As(err, &unsupported) {
				s.log(protocol.LogRecord{
					Level: protocol.LogWarn, Event: protocol.LogMessageIgnored,
					MessageType: unsupported.Type, MessageID: unsupported.ID, Reason: "unsupported_message_type",
				})
				continue
			}
			if s.config.IgnoreInvalidMessages {
				s.log(protocol.LogRecord{Level: protocol.LogWarn, Event: protocol.LogMessageIgnored, Reason: "invalid_message"})
				if reply, ok := rpcerror.ForInvalidMessage(s.config.Version, data); ok {
					_ = conn.send(conn.ctx, reply)
				}
				continue
			}
			// Anything else (malformed JSON, wrong array shape, invalid
			// UTF-8, ...) is a framing failure that closes the connection,
			// matching csms.Server's read loop.
			return err
		}
		switch value := message.(type) {
		case protocol.CallResult, protocol.CallError:
			conn.resolve(message)
		case protocol.Call:
			s.dispatch(conn, value)
		case protocol.CallResultError:
			s.dispatchCallResultError(conn, value)
		}
	}
}

// dispatchCallResultError runs Config.OnCallResultError off the read loop, so
// the callback may itself use Call. It is dropped if the handler queue is
// full.
func (s *Station) dispatchCallResultError(conn *stationConn, message protocol.CallResultError) {
	record := protocol.LogRecord{
		Level: protocol.LogWarn, Event: protocol.LogCallResultError,
		MessageType: protocol.CallResultErrorType, MessageID: message.ID, ErrorCode: message.Code,
	}
	s.log(record)
	if s.config.OnCallResultError == nil {
		return
	}
	select {
	case s.pendingSlots <- struct{}{}:
	default:
		return
	}
	previous, finished := s.nextInOrder(conn)
	conn.handlerWG.Add(1)
	conn.inFlight.Add(1)
	go func() {
		defer conn.handlerWG.Done()
		defer conn.inFlight.Add(-1)
		defer func() { <-s.pendingSlots }()
		defer endTurn(finished)
		waitTurn(previous)
		select {
		case s.handlerSlots <- struct{}{}:
		case <-conn.closed:
			return
		}
		// A slot can free up and the connection end at the same moment, in
		// which case select picks either. A closed connection's messages are
		// dropped.
		if conn.ctx.Err() != nil {
			<-s.handlerSlots
			return
		}
		defer func() {
			if recover() != nil {
				record.Level, record.Reason = protocol.LogError, "on_call_result_error_panic"
				s.log(record)
			}
			<-s.handlerSlots
		}()
		s.config.OnCallResultError(s, message)
	}()
}

// nextInOrder, with a single handler slot, returns the channel the next
// handler must wait on (nil if none) and the one it must close when done, so
// messages are handled in arrival order, mirroring
// csms.Session.startHandler. Both are nil with more slots.
func (s *Station) nextInOrder(conn *stationConn) (previous, finished chan struct{}) {
	if cap(s.handlerSlots) != 1 {
		return nil, nil
	}
	previous, finished = conn.lastHandler, make(chan struct{})
	conn.lastHandler = finished
	return previous, finished
}

// waitTurn blocks until previous, if any, is closed.
func waitTurn(previous chan struct{}) {
	if previous != nil {
		<-previous
	}
}

// endTurn closes finished, if any.
func endTurn(finished chan struct{}) {
	if finished != nil {
		close(finished)
	}
}

// dispatch runs the handler for an inbound CALL in a goroutine. It must not
// block: the read loop calling it also delivers the responses to the
// Station's own Calls. A CALL beyond Config.MaxQueuedHandlers is refused, and
// a panicking handler is answered with InternalError.
func (s *Station) dispatch(conn *stationConn, call protocol.Call) {
	s.handlersMu.RLock()
	handler, ok := s.handlers[call.Action]
	s.handlersMu.RUnlock()
	observed := s.observeCall(call)
	if !ok {
		observed.received()
		observed.rejected(protocol.LogWarn, protocol.NotImplemented, "action_not_registered")
		_ = conn.send(conn.ctx, protocol.CallError{
			ID: call.ID, Code: "NotImplemented",
			Description: "no station handler registered for " + call.Action, Details: json.RawMessage(`{}`),
		})
		return
	}
	select {
	case s.pendingSlots <- struct{}{}:
	default:
		// Every pendingSlots slot is already running or waiting for a free
		// handlerSlots slot: reject this one immediately instead of
		// piling up an unbounded number of goroutines (each holding its
		// own stack and the CALL's payload) waiting behind them.
		observed.rejected(protocol.LogWarn, protocol.GenericError, "handler_queue_full")
		_ = conn.send(conn.ctx, protocol.CallError{
			ID: call.ID, Code: "GenericError",
			Description: "too many pending calls", Details: json.RawMessage(`{}`),
		})
		return
	}
	previous, finished := s.nextInOrder(conn)
	conn.handlerWG.Add(1)
	conn.inFlight.Add(1)
	go func() {
		defer conn.handlerWG.Done()
		defer conn.inFlight.Add(-1)
		defer func() { <-s.pendingSlots }()
		defer endTurn(finished)
		waitTurn(previous)
		select {
		case s.handlerSlots <- struct{}{}:
		case <-conn.closed:
			return
		}
		// A slot can free up and the connection end at the same moment, in
		// which case select picks either. A closed connection's messages are
		// dropped.
		if conn.ctx.Err() != nil {
			<-s.handlerSlots
			return
		}
		// A per-call bound, not just conn.ctx directly: conn.ctx only ends
		// when the whole connection does, so without this a handler that
		// never returns permanently occupies its handlerSlots slot,
		// matching why csms.Session.startHandler bounds its own handler
		// invocations by Config.CallTimeout instead of only the session's
		// ctx. This ctx also covers the response sends below (not just the
		// handler call), matching csms.Server.handleCall's own scoping.
		ctx := conn.ctx
		if s.config.CallTimeout > 0 {
			var cancel context.CancelFunc
			ctx, cancel = context.WithTimeout(conn.ctx, s.config.CallTimeout)
			defer cancel()
		}
		// Recover before releasing the slot: a single closure makes that
		// order explicit in the code instead of relying on two separate
		// defers' LIFO registration order, which would silently keep
		// working even if someone later reordered the two statements.
		defer func() {
			if recover() != nil {
				observed.rejected(protocol.LogError, protocol.InternalError, "handler_panic")
				_ = conn.send(ctx, protocol.CallError{ID: call.ID, Code: "InternalError", Description: "internal error", Details: json.RawMessage(`{}`)})
			}
			<-s.handlerSlots
		}()
		observed.start = time.Now()
		observed.received()
		payload, err := handler(ctx, call.Payload)
		if err != nil {
			var callErr *CallError
			if errors.As(err, &callErr) {
				response := normalizeCallError(s.config.Version, callErr)
				response.ID = call.ID
				observed.rejected(protocol.LogWarn, response.Code, "handler_error")
				_ = conn.send(ctx, response)
				return
			}
			// Other errors are not sent as they are, since their text may hold
			// internal details. A handler returns *CallError to choose what
			// the CSMS sees.
			observed.rejected(protocol.LogWarn, protocol.InternalError, "handler_error")
			_ = conn.send(ctx, protocol.CallError{ID: call.ID, Code: "InternalError", Description: "internal error", Details: json.RawMessage(`{}`)})
			return
		}
		if err := conn.send(ctx, protocol.CallResult{ID: call.ID, Payload: payload}); err != nil {
			observed.rejected(protocol.LogError, protocol.InternalError, "response_write_failed")
			// Not ctx, which may be what failed the write: the CSMS is
			// waiting for an answer as long as the connection is up.
			_ = conn.send(conn.ctx, protocol.CallError{ID: call.ID, Code: "InternalError", Description: "internal error", Details: json.RawMessage(`{}`)})
			return
		}
		observed.completed()
	}()
}

func (s *Station) handle(action string, handler func(context.Context, json.RawMessage) (json.RawMessage, error)) error {
	s.handlersMu.Lock()
	defer s.handlersMu.Unlock()
	if _, exists := s.handlers[action]; exists {
		return fmt.Errorf("%w: %q", ErrHandlerAlreadyRegistered, action)
	}
	s.handlers[action] = handler
	return nil
}

// isNilType reports whether value is a nil interface or a nil pointer,
// mirroring csms's typed_handler.go isNilType — Handle's type parameters
// must be non-pointer generated payload types, not pointers to them.
func isNilType[T any](value T) bool {
	typeOf := reflect.TypeOf(value)
	return typeOf == nil || typeOf.Kind() == reflect.Pointer
}

// generateUniqueID recovers from a panicking generator and validates the
// resulting ID's length, mirroring csms/call.go's generateUniqueID.
func generateUniqueID(generator func() string) (id string, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			id = ""
			err = fmt.Errorf("%w: generator panic: %v", ErrUniqueIDGeneration, recovered)
		}
	}()
	if generator == nil {
		return "", fmt.Errorf("%w: generator is nil", ErrUniqueIDGeneration)
	}
	id = generator()
	if length := utf8.RuneCountInString(id); length == 0 || length > protocol.MaxUniqueIDLength {
		return "", fmt.Errorf("%w: ID must contain 1 to %d characters", ErrUniqueIDGeneration, protocol.MaxUniqueIDLength)
	}
	return id, nil
}
