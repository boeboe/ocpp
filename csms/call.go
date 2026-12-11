package csms

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/seanlee0923/ocpp/internal/jsonint"
	"github.com/seanlee0923/ocpp/protocol"
)

// RemoteCallError is a CALLERROR returned by a Charging Station.
type RemoteCallError = protocol.RemoteError

// Call sends a generated request to a Charging Station and waits for the
// matching generated confirmation or CALLERROR. Unless
// Config.AllowConcurrentCalls is set, it first waits for earlier Calls on the
// session to finish.
func Call[Request protocol.Payload, Confirmation protocol.Payload](
	ctx context.Context,
	session *Session,
	request Request,
) (Confirmation, error) {
	var zero Confirmation
	if session == nil {
		return zero, fmt.Errorf("session is nil")
	}
	if isNilType(request) || isNilType(zero) {
		return zero, fmt.Errorf("Call requires non-pointer generated request and confirmation payloads")
	}
	if request.Direction() != protocol.RequestPayload || zero.Direction() != protocol.ConfirmationPayload {
		return zero, fmt.Errorf("Call requires a request followed by a confirmation")
	}
	if request.Version() != session.Version() {
		return zero, fmt.Errorf("request version %s does not match session version %s", request.Version(), session.Version())
	}
	if zero.Version() != request.Version() || zero.ActionName() != request.ActionName() {
		return zero, fmt.Errorf("request and confirmation metadata do not match")
	}
	if err := request.Validate(); err != nil {
		return zero, fmt.Errorf("validate outgoing %s request: %w", request.ActionName(), err)
	}
	payload, err := json.Marshal(request)
	if err != nil {
		return zero, fmt.Errorf("marshal outgoing %s request: %w", request.ActionName(), err)
	}
	id, err := generateUniqueID(session.uniqueIDGenerator)
	if err != nil {
		return zero, err
	}
	response, err := session.registerCall(id)
	if err != nil {
		if errors.Is(err, ErrTooManyPendingCalls) {
			session.recordMetric(MetricEvent{
				Type: MetricOutboundCallRejected, Identity: session.identity, Version: session.version,
				MessageType: protocol.CallType, Action: request.ActionName(),
			})
		}
		return zero, err
	}
	defer session.unregisterCall(id)
	start := time.Now()
	metric := MetricEvent{
		Identity: session.identity, Version: session.version,
		MessageType: protocol.CallType, Action: request.ActionName(),
	}
	// finish records how the call ended. Duration is measured from when the
	// call was admitted, so it includes writing the CALL.
	finish := func(eventType MetricEventType) {
		metric.Type, metric.Duration = eventType, time.Since(start)
		session.recordMetric(metric)
	}

	callCtx := ctx
	cancel := func() {}
	if _, hasDeadline := ctx.Deadline(); !hasDeadline && session.callTimeout > 0 {
		callCtx, cancel = context.WithTimeout(ctx, session.callTimeout)
	}
	defer cancel()
	release, err := session.acquireCallSlot(callCtx)
	if err != nil {
		finish(classifyContextOutcome(callCtx.Err()))
		return zero, err
	}
	defer release()
	if err := session.send(callCtx, protocol.Call{ID: id, Action: request.ActionName(), Payload: payload}); err != nil {
		finish(classifyContextOutcome(cmp.Or(callCtx.Err(), err)))
		return zero, err
	}
	session.recordMetric(MetricEvent{
		Type: MetricOutboundCallSent, Identity: session.identity, Version: session.version,
		MessageType: protocol.CallType, Action: request.ActionName(),
	})

	select {
	case outcome := <-response:
		if outcome.err != nil {
			var remoteErr *RemoteCallError
			if errors.As(outcome.err, &remoteErr) {
				metric.ErrorCode = remoteErr.Code
			}
			finish(MetricOutboundCallFailed)
			return zero, outcome.err
		}
		if err := zero.ValidateJSON(outcome.result.Payload); err != nil {
			finish(MetricOutboundCallFailed)
			return zero, fmt.Errorf("invalid %s confirmation from Charging Station: %w", request.ActionName(), err)
		}
		if err := jsonint.Unmarshal(outcome.result.Payload, &zero); err != nil {
			finish(MetricOutboundCallFailed)
			return zero, fmt.Errorf("decode %s confirmation: %w", request.ActionName(), err)
		}
		finish(MetricOutboundCallCompleted)
		return zero, nil
	case <-callCtx.Done():
		finish(classifyContextOutcome(callCtx.Err()))
		return zero, callCtx.Err()
	case <-session.Done():
		finish(MetricOutboundCallFailed)
		if err := session.Err(); err != nil {
			return zero, err
		}
		return zero, ErrSessionClosed
	}
}

// classifyContextOutcome maps a context's terminal error to the matching
// outbound-call metric type. A nil or non-context error (for example a
// transport write failure unrelated to ctx) yields MetricOutboundCallFailed.
func classifyContextOutcome(err error) MetricEventType {
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return MetricOutboundCallTimeout
	case errors.Is(err, context.Canceled):
		return MetricOutboundCallCanceled
	default:
		return MetricOutboundCallFailed
	}
}

func generateUniqueID(generator UniqueIDGenerator) (id string, err error) {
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
