package csms

import (
	"context"
	"sync"

	"github.com/seanlee0923/ocpp/protocol"
)

// The metric types are defined in protocol so that a Server and a
// station.Station can share a Metrics implementation.
type (
	MetricEventType = protocol.MetricEventType
	MetricEvent     = protocol.MetricEvent
	Metrics         = protocol.Metrics
	MetricsFunc     = protocol.MetricsFunc
)

const (
	MetricSessionConnected      = protocol.MetricSessionConnected
	MetricSessionDisconnected   = protocol.MetricSessionDisconnected
	MetricCallReceived          = protocol.MetricCallReceived
	MetricCallCompleted         = protocol.MetricCallCompleted
	MetricCallRejected          = protocol.MetricCallRejected
	MetricSendReceived          = protocol.MetricSendReceived
	MetricSendCompleted         = protocol.MetricSendCompleted
	MetricSendDropped           = protocol.MetricSendDropped
	MetricOutboundCallRejected  = protocol.MetricOutboundCallRejected
	MetricOutboundCallSent      = protocol.MetricOutboundCallSent
	MetricOutboundCallCompleted = protocol.MetricOutboundCallCompleted
	MetricOutboundCallFailed    = protocol.MetricOutboundCallFailed
	MetricOutboundCallTimeout   = protocol.MetricOutboundCallTimeout
	MetricOutboundCallCanceled  = protocol.MetricOutboundCallCanceled
	// MetricSessionConnectFailed is recorded only by a station.Station.
	MetricSessionConnectFailed = protocol.MetricSessionConnectFailed
)

// maxConcurrentMetricDispatch is the capacity of a Server's metric queue,
// shared by all its sessions. Events beyond it are dropped, which bounds
// memory if Record is slow or stuck.
const maxConcurrentMetricDispatch = 1024

// metricDispatchWorkers is how many goroutines drain a Server's metric queue.
const metricDispatchWorkers = 32

// startMetricDispatch starts the workers that pass queued events to
// metrics.Record until stop is closed, tracking them in wg. queue is never
// closed, because recordMetric may still be sending to it.
func startMetricDispatch(queue chan MetricEvent, stop <-chan struct{}, wg *sync.WaitGroup, metrics Metrics) {
	for range metricDispatchWorkers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case event := <-queue:
					func() {
						// A diagnostic hook must not be able to take down
						// the protocol server.
						defer func() { _ = recover() }()
						metrics.Record(context.Background(), event)
					}()
				case <-stop:
					return
				}
			}
		}()
	}
}

// recordMetric queues event for the metric workers without blocking,
// dropping it if the queue is full. It is a method of Session because Call
// has no Server.
func (s *Session) recordMetric(event MetricEvent) {
	if s.metricQueue == nil {
		return
	}
	select {
	case s.metricQueue <- event:
	default:
		// The queue is full — every dispatch worker is busy long enough
		// that maxConcurrentMetricDispatch events are already pending;
		// drop this one rather than block or grow the queue unboundedly.
	}
}
