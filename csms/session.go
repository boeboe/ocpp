package csms

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
	"github.com/seanlee0923/ocpp/protocol"
)

var (
	ErrSessionClosed       = errors.New("OCPP session is closed")
	ErrSessionReplaced     = errors.New("OCPP session was replaced")
	ErrServerShutdown      = errors.New("OCPP server is shutting down")
	ErrPongTimeout         = errors.New("WebSocket pong timeout")
	ErrIdleTimeout         = errors.New("OCPP session idle timeout")
	ErrTooManyPendingCalls = errors.New("too many pending OCPP calls")
	ErrDuplicateUniqueID   = errors.New("duplicate OCPP unique ID")
	ErrHandlerQueueFull    = errors.New("OCPP handler queue is full")
)

type SessionState uint32

const (
	SessionActive SessionState = iota + 1
	SessionClosing
	SessionClosed
)

type callOutcome struct {
	result *protocol.CallResult
	err    error
}

// Session represents one server-owned Charging Station WebSocket connection.
// Applications may inspect it, close it, and pass it to Call or typed profile
// methods. Raw frame writes are intentionally not exposed.
type Session struct {
	identity        string
	version         protocol.Version
	principal       Principal
	conn            *websocket.Conn
	writeMu         sync.Mutex
	pendingMu       sync.Mutex
	pending         map[string]chan callOutcome
	maxPendingCalls int
	callTimeout     time.Duration
	writeTimeout    time.Duration
	pingInterval    time.Duration
	pongTimeout     time.Duration
	idleTimeout     time.Duration
	ctx             context.Context
	cancel          context.CancelCauseFunc
	handlerSlots    chan struct{}
	// lastHandler is closed when the most recently admitted handler finishes.
	// Only the read loop touches it.
	lastHandler       chan struct{}
	callSlot          chan struct{} // nil when concurrent CALLs are allowed
	onFrame           func(protocol.Frame)
	pendingSlots      chan struct{}
	handlerWG         sync.WaitGroup
	readDone          chan struct{}
	uniqueIDGenerator func() string
	metricQueue       chan MetricEvent
	closed            chan struct{}
	close             sync.Once
	// replaced is set, under pendingMu, once another connection has taken over.
	replaced       atomic.Bool
	errMu          sync.RWMutex
	closeErr       error
	connectedAt    time.Time
	state          atomic.Uint32
	lastReceivedAt atomic.Int64
	lastSentAt     atomic.Int64
	lastPongAt     atomic.Int64
}

func (s *Session) Identity() string          { return s.identity }
func (s *Session) Version() protocol.Version { return s.version }
func (s *Session) Done() <-chan struct{}     { return s.closed }

func (s *Session) Principal() Principal {
	return Principal{ID: s.principal.ID, Attributes: cloneAttributes(s.principal.Attributes)}
}

func (s *Session) Context() context.Context { return s.ctx }

func (s *Session) Err() error {
	s.errMu.RLock()
	defer s.errMu.RUnlock()
	return s.closeErr
}

type SessionInfo struct {
	Identity       string
	Version        protocol.Version
	PrincipalID    string
	RemoteAddr     string
	ConnectedAt    time.Time
	LastReceivedAt time.Time
	LastSentAt     time.Time
	LastPongAt     time.Time
	State          SessionState
}

func (s *Session) Info() SessionInfo {
	remoteAddr := ""
	if s.conn != nil && s.conn.RemoteAddr() != nil {
		remoteAddr = s.conn.RemoteAddr().String()
	}
	return SessionInfo{
		Identity: s.identity, Version: s.version,
		PrincipalID: s.principal.ID,
		RemoteAddr:  remoteAddr, ConnectedAt: s.connectedAt,
		LastReceivedAt: loadTime(&s.lastReceivedAt),
		LastSentAt:     loadTime(&s.lastSentAt),
		LastPongAt:     loadTime(&s.lastPongAt),
		State:          SessionState(s.state.Load()),
	}
}

func (s *Session) markReceived() { s.lastReceivedAt.Store(time.Now().UnixNano()) }
func (s *Session) markSent()     { s.lastSentAt.Store(time.Now().UnixNano()) }
func (s *Session) markPong()     { s.lastPongAt.Store(time.Now().UnixNano()) }

// touchReadDeadline pushes the read deadline out by a full pongTimeout. Only
// called from the read goroutine, including the ping/pong handlers gorilla
// runs inside a read.
func (s *Session) touchReadDeadline() error {
	if s.pongTimeout <= 0 {
		return nil
	}
	return s.conn.SetReadDeadline(time.Now().Add(s.pongTimeout))
}

func loadTime(value *atomic.Int64) time.Time {
	nanoseconds := value.Load()
	if nanoseconds == 0 {
		return time.Time{}
	}
	return time.Unix(0, nanoseconds)
}

func (s *Session) registerCall(id string) (<-chan callOutcome, error) {
	s.pendingMu.Lock()
	defer s.pendingMu.Unlock()
	if s.replaced.Load() {
		return nil, ErrSessionReplaced
	}
	select {
	case <-s.closed:
		return nil, ErrSessionClosed
	default:
	}
	if s.maxPendingCalls > 0 && len(s.pending) >= s.maxPendingCalls {
		return nil, ErrTooManyPendingCalls
	}
	if _, exists := s.pending[id]; exists {
		return nil, fmt.Errorf("%w %q", ErrDuplicateUniqueID, id)
	}
	response := make(chan callOutcome, 1)
	s.pending[id] = response
	return response, nil
}

func (s *Session) unregisterCall(id string) {
	s.pendingMu.Lock()
	delete(s.pending, id)
	s.pendingMu.Unlock()
}

// acquireCallSlot waits for this session's turn to have a CALL in flight. The
// returned function ends the turn.
func (s *Session) acquireCallSlot(ctx context.Context) (func(), error) {
	if s.callSlot == nil {
		return func() {}, nil
	}
	select {
	case s.callSlot <- struct{}{}:
	case <-ctx.Done():
		return nil, fmt.Errorf("waiting for the previous CALL: %w", ctx.Err())
	case <-s.closed:
		return nil, s.Err()
	}
	// A replaced session sends nothing more.
	if s.replaced.Load() {
		<-s.callSlot
		return nil, ErrSessionReplaced
	}
	// A closing session fails its pending CALL, which frees the turn before
	// s.closed is closed. s.ctx is canceled before that, so check it here
	// instead of writing to a connection that is going away.
	if s.ctx.Err() != nil {
		<-s.callSlot
		if cause := s.Err(); cause != nil {
			return nil, cause
		}
		return nil, ErrSessionClosed
	}
	return func() { <-s.callSlot }, nil
}

func (s *Session) resolve(message protocol.Message) bool {
	s.pendingMu.Lock()
	response, ok := s.pending[message.UniqueID()]
	if ok {
		delete(s.pending, message.UniqueID())
	}
	s.pendingMu.Unlock()
	if !ok {
		return false
	}
	switch value := message.(type) {
	case protocol.CallResult:
		response <- callOutcome{result: &value}
	case protocol.CallError:
		response <- callOutcome{err: &RemoteCallError{
			Code: value.Code, Description: value.Description, Details: value.Details,
		}}
	default:
		response <- callOutcome{err: fmt.Errorf("unexpected OCPP response type %d", message.Type())}
	}
	return true
}

func (s *Session) observeFrame(direction protocol.FrameDirection, data []byte) {
	if s.onFrame != nil {
		s.onFrame(protocol.Frame{Direction: direction, Data: data})
	}
}

// send is the only raw frame write path. Public callers use Call or typed
// profile methods so outbound CALLs are always registered and correlated.
func (s *Session) send(ctx context.Context, message protocol.Message) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	data, err := protocol.Encode(message)
	if err != nil {
		return err
	}
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	select {
	case <-s.closed:
		return ErrSessionClosed
	default:
	}
	// Before the deadline is set, so a slow hook does not eat into it.
	s.observeFrame(protocol.FrameOutbound, data)
	deadline, hasDeadline := ctx.Deadline()
	// The hook may have used up the time ctx had left. Writing with a deadline
	// already past would time out, and a timed-out write is permanent.
	if hasDeadline && !time.Now().Before(deadline) {
		return context.DeadlineExceeded
	}
	// Whether the deadline actually handed to the socket is ctx's own, which
	// decides how to report a timeout from it below.
	deadlineFromCtx := hasDeadline
	if s.writeTimeout > 0 {
		configured := time.Now().Add(s.writeTimeout)
		if !hasDeadline || configured.Before(deadline) {
			deadline, hasDeadline = configured, true
			deadlineFromCtx = false
		}
	}
	if hasDeadline {
		if err := s.conn.SetWriteDeadline(deadline); err != nil {
			return err
		}
	} else {
		_ = s.conn.SetWriteDeadline(time.Time{})
	}
	if err := s.conn.WriteMessage(websocket.TextMessage, data); err != nil {
		// A write that hit ctx's deadline fails with a plain "i/o timeout";
		// report it as the context's error.
		result := ctxWriteError(ctx, deadlineFromCtx, err)
		// gorilla/websocket fails every write after a failed one, so close the
		// session and let the Charging Station reconnect.
		_ = s.closeWithError(fmt.Errorf("%w: write failed: %v", ErrSessionClosed, err))
		return result
	}
	s.markSent()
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

func (s *Session) result(ctx context.Context, id string, payload any) error {
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return s.send(ctx, protocol.CallResult{ID: id, Payload: raw})
}

func (s *Session) Close() error {
	return s.closeWithError(ErrSessionClosed)
}

// replacedResponseGrace is how long a replaced session with unanswered Calls
// stays open for their responses.
const replacedResponseGrace = 3 * time.Second

// retire closes a session that another connection has taken over from. A
// Charging Station may answer and reconnect at once, so a response can still
// be unread when the new connection is ready. Until the Calls are answered or
// the grace period ends, the session only reads responses: it sends no Call
// and handles nothing.
func (s *Session) retire() {
	s.pendingMu.Lock()
	s.replaced.Store(true)
	waiting := len(s.pending) > 0
	s.pendingMu.Unlock()
	if !waiting {
		_ = s.closeWithError(ErrSessionReplaced)
		return
	}
	go func() {
		defer func() { _ = s.closeWithError(ErrSessionReplaced) }()
		timeout := time.NewTimer(replacedResponseGrace)
		defer timeout.Stop()
		ticker := time.NewTicker(5 * time.Millisecond)
		defer ticker.Stop()
		for {
			s.pendingMu.Lock()
			waiting := len(s.pending)
			s.pendingMu.Unlock()
			if waiting == 0 {
				return
			}
			select {
			case <-ticker.C:
			case <-timeout.C:
				return
			case <-s.closed:
				return
			}
		}
	}()
}

func (s *Session) closeWithError(cause error) error {
	var err error
	s.close.Do(func() {
		s.state.Store(uint32(SessionClosing))
		if cause == nil {
			cause = ErrSessionClosed
		}
		// Whatever ends a replaced session, such as the station closing its
		// old connection, the replacement is why.
		if s.replaced.Load() {
			cause = ErrSessionReplaced
		}
		s.errMu.Lock()
		s.closeErr = cause
		s.errMu.Unlock()
		s.cancel(cause)
		s.pendingMu.Lock()
		pending := s.pending
		s.pending = make(map[string]chan callOutcome)
		s.pendingMu.Unlock()
		for _, response := range pending {
			response <- callOutcome{err: cause}
		}
		code, reason := publicCloseReason(cause)
		deadline := time.Now().Add(s.writeTimeout)
		if s.writeTimeout <= 0 {
			deadline = time.Now().Add(5 * time.Second)
		}
		_ = s.conn.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(code, reason), deadline)
		err = s.conn.Close()
		close(s.closed)
		s.state.Store(uint32(SessionClosed))
	})
	return err
}

func publicCloseReason(cause error) (int, string) {
	switch {
	case errors.Is(cause, ErrServerShutdown):
		return websocket.CloseGoingAway, "server shutdown"
	case errors.Is(cause, ErrSessionReplaced):
		return websocket.CloseNormalClosure, "session replaced"
	case errors.Is(cause, ErrIdleTimeout):
		return websocket.CloseNormalClosure, "idle timeout"
	case errors.Is(cause, ErrPongTimeout):
		return websocket.CloseGoingAway, "pong timeout"
	case errors.Is(cause, protocol.ErrInvalidMessage):
		return websocket.CloseProtocolError, "invalid OCPP message"
	default:
		return websocket.CloseNormalClosure, "session closed"
	}
}

// startHandler runs run in a goroutine once a handler slot is free. It never
// blocks, since the read loop calling it also delivers the responses to this
// session's own Calls. It returns ErrHandlerQueueFull if too many messages
// are already waiting, or the closing cause if the session is done.
func (s *Session) startHandler(run func(context.Context)) error {
	select {
	case s.pendingSlots <- struct{}{}:
	case <-s.ctx.Done():
		return context.Cause(s.ctx)
	default:
		return ErrHandlerQueueFull
	}
	// With a single handler slot, each handler also waits for the one before
	// it, so messages are handled in arrival order. The slot alone would not
	// do that: goroutines do not reach it in the order they were started.
	var previous, finished chan struct{}
	if cap(s.handlerSlots) == 1 {
		previous, finished = s.lastHandler, make(chan struct{})
		s.lastHandler = finished
	}
	s.handlerWG.Add(1)
	go func() {
		defer s.handlerWG.Done()
		defer func() { <-s.pendingSlots }()
		if finished != nil {
			defer close(finished)
		}
		if previous != nil {
			<-previous
		}
		select {
		case s.handlerSlots <- struct{}{}:
		case <-s.ctx.Done():
			return
		}
		defer func() { <-s.handlerSlots }()
		// A slot can free up and the session end at the same moment, in which
		// case select picks either. A closed session's messages are dropped.
		if s.ctx.Err() != nil {
			return
		}
		// A per-call bound, not just s.ctx directly: s.ctx is only
		// canceled when the whole session ends, so without this a
		// handler that never returns permanently occupies its
		// handlerSlots slot (starving every later CALL/SEND once
		// MaxConcurrentHandlers is exhausted) and never gives a
		// well-behaved handler any way to notice it should stop.
		ctx := s.ctx
		if s.callTimeout > 0 {
			var cancel context.CancelFunc
			ctx, cancel = context.WithTimeout(s.ctx, s.callTimeout)
			defer cancel()
		}
		run(ctx)
	}()
	return nil
}

func (s *Session) waitHandlers(ctx context.Context) error {
	select {
	case <-s.readDone:
	case <-ctx.Done():
		return ctx.Err()
	}
	done := make(chan struct{})
	go func() {
		s.handlerWG.Wait()
		close(done)
	}()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *Session) pingLoop() {
	if s.pingInterval <= 0 {
		return
	}
	ticker := time.NewTicker(s.pingInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			deadline := time.Now().Add(s.writeTimeout)
			if s.writeTimeout <= 0 {
				deadline = time.Now().Add(5 * time.Second)
			}
			if err := s.conn.WriteControl(websocket.PingMessage, nil, deadline); err != nil {
				_ = s.closeWithError(err)
				return
			}
		case <-s.closed:
			return
		}
	}
}

func (s *Session) idleLoop() {
	if s.idleTimeout <= 0 {
		return
	}
	interval := s.idleTimeout / 2
	if interval > time.Second {
		interval = time.Second
	}
	if interval <= 0 {
		interval = time.Millisecond
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			if time.Since(loadTime(&s.lastReceivedAt)) >= s.idleTimeout {
				_ = s.closeWithError(ErrIdleTimeout)
				return
			}
		case <-s.closed:
			return
		}
	}
}
