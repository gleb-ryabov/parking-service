package session

import (
	"fmt"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/metric"
)

// Time constants expressed in seconds.
const (
	minute    = 60
	minutes5  = minute * 5
	minutes15 = minute * 15
	minutes30 = minute * 30
	hour      = minute * 60
	hours2    = hour * 2
	hours3    = hour * 3
	hours8    = hour * 8
	day       = hour * 24
	days2     = day * 2
	week      = day * 7
)

// sessionMetrics holds metrics related to parking sessions.
type sessionMetrics struct {
	sessionStarted  metric.Int64Counter
	sessionClosed   metric.Int64Counter
	sessionDuration metric.Float64Histogram
}

// newSessionMetrics creates and initializes parking session metrics.
func newSessionMetrics() (*sessionMetrics, error) {
	const op = "service.session.newSessionMetrics"

	meter := otel.Meter(serviceName)

	sessionStarted, err := meter.Int64Counter(
		"parking.sessions.started",
		metric.WithDescription("Number of successfully started parking sessions"),
		metric.WithUnit("{session}"),
	)
	if err != nil {
		return nil, fmt.Errorf("%s: failed to create sessionStarted metric: %w", op, err)
	}

	sessionClosed, err := meter.Int64Counter(
		"parking.sessions.closed",
		metric.WithDescription("Number of successfully closed parking sessions"),
		metric.WithUnit("{session}"),
	)
	if err != nil {
		return nil, fmt.Errorf("%s: failed to create sessionClosed metric: %w", op, err)
	}

	sessionDuration, err := meter.Float64Histogram(
		"parking.sessions.duration",
		metric.WithDescription("Duration of completed parking sessions."),
		metric.WithUnit("s"),
		metric.WithExplicitBucketBoundaries(
			minute,
			minutes5,
			minutes15,
			minutes30,
			hour,
			hours2,
			hours3,
			hours8,
			day,
			days2,
			week,
		),
	)
	if err != nil {
		return nil, fmt.Errorf("%s: failed to create sessionDuration metric: %w", op, err)
	}

	return &sessionMetrics{
		sessionStarted:  sessionStarted,
		sessionClosed:   sessionClosed,
		sessionDuration: sessionDuration,
	}, nil
}
