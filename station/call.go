package station

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/seanlee0923/ocpp/internal/jsonint"
	"github.com/seanlee0923/ocpp/protocol"
)

// Call sends a generated request to the CSMS and waits for the matching
// generated confirmation or CALLERROR. It is the Station-initiated mirror
// of csms.Call, including waiting for earlier Calls unless
// Config.AllowConcurrentCalls is set.
func Call[Request protocol.Payload, Confirmation protocol.Payload](
	ctx context.Context,
	s *Station,
	request Request,
) (Confirmation, error) {
	var zero Confirmation
	if s == nil {
		return zero, fmt.Errorf("station: Station is nil")
	}
	if isNilType(request) || isNilType(zero) {
		return zero, fmt.Errorf("station: Call requires non-pointer generated request and confirmation payloads")
	}
	if request.Direction() != protocol.RequestPayload || zero.Direction() != protocol.ConfirmationPayload {
		return zero, fmt.Errorf("station: Call requires a request followed by a confirmation")
	}
	if request.Version() != s.config.Version {
		return zero, fmt.Errorf("station: request version %s does not match station version %s", request.Version(), s.config.Version)
	}
	if zero.Version() != request.Version() || zero.ActionName() != request.ActionName() {
		return zero, fmt.Errorf("station: request and confirmation metadata do not match")
	}
	if err := request.Validate(); err != nil {
		return zero, fmt.Errorf("station: validate outgoing %s request: %w", request.ActionName(), err)
	}
	conn, err := s.currentConn()
	if err != nil {
		return zero, err
	}
	payload, err := json.Marshal(request)
	if err != nil {
		return zero, fmt.Errorf("station: marshal outgoing %s request: %w", request.ActionName(), err)
	}
	id, err := generateUniqueID(s.uniqueIDGen)
	if err != nil {
		return zero, err
	}
	metric := protocol.MetricEvent{MessageType: protocol.CallType, Action: request.ActionName()}
	response, err := conn.registerCall(id, s.config.MaxPendingCalls)
	if err != nil {
		if errors.Is(err, ErrTooManyPendingCalls) {
			metric.Type = protocol.MetricOutboundCallRejected
			s.record(metric)
		}
		return zero, err
	}
	defer conn.unregisterCall(id)
	start := time.Now()
	// finish records how the call ended.
	finish := func(eventType protocol.MetricEventType) {
		metric.Type, metric.Duration = eventType, time.Since(start)
		s.record(metric)
	}

	callCtx := ctx
	cancel := func() {}
	if _, hasDeadline := ctx.Deadline(); !hasDeadline && s.config.CallTimeout > 0 {
		callCtx, cancel = context.WithTimeout(ctx, s.config.CallTimeout)
	}
	defer cancel()

	release, err := conn.acquireCallSlot(callCtx)
	if err != nil {
		finish(contextOutcome(callCtx.Err()))
		return zero, err
	}
	defer release()

	if err := conn.send(callCtx, protocol.Call{ID: id, Action: request.ActionName(), Payload: payload}); err != nil {
		finish(contextOutcome(cmp.Or(callCtx.Err(), err)))
		return zero, err
	}
	s.record(protocol.MetricEvent{Type: protocol.MetricOutboundCallSent, MessageType: protocol.CallType, Action: request.ActionName()})

	select {
	case outcome := <-response:
		if outcome.err != nil {
			var remote *RemoteCallError
			if errors.As(outcome.err, &remote) {
				metric.ErrorCode = remote.Code
			}
			finish(protocol.MetricOutboundCallFailed)
			return zero, outcome.err
		}
		if err := zero.ValidateJSON(outcome.payload); err != nil {
			finish(protocol.MetricOutboundCallFailed)
			return zero, fmt.Errorf("station: invalid %s confirmation from CSMS: %w", request.ActionName(), err)
		}
		if err := jsonint.Unmarshal(outcome.payload, &zero); err != nil {
			finish(protocol.MetricOutboundCallFailed)
			return zero, fmt.Errorf("station: decode %s confirmation: %w", request.ActionName(), err)
		}
		finish(protocol.MetricOutboundCallCompleted)
		return zero, nil
	case <-callCtx.Done():
		finish(contextOutcome(callCtx.Err()))
		return zero, callCtx.Err()
	case <-conn.closed:
		finish(protocol.MetricOutboundCallFailed)
		return zero, ErrNotConnected
	}
}
