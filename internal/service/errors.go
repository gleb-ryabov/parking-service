package service

import (
	"errors"
	"fmt"

	"github.com/rs/zerolog"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"

	"parking/internal/repository"
)

var (
	// ErrNotFound is returned when an entity is not found.
	ErrNotFound = errors.New("not found")
	// ErrAlreadyExists is returned when an entity already exists.
	ErrAlreadyExists = errors.New("already exists")
	// ErrConstraintViolated is returned when a database constraint is violated.
	ErrConstraintViolated = errors.New("constraint violated")
	// ErrInvalidData is returned when input data is invalid.
	ErrInvalidData = errors.New("invalid data")
	// ErrInternal is returned when an unexpected internal error occurs.
	ErrInternal = errors.New("internal error")
)

// HandleError maps and logs errors to service errors.
func HandleError(err error, l *zerolog.Logger, span trace.Span, msg string) error {
	if err == nil {
		return nil
	}

	l.Error().Err(err).Msg(msg)

	span.RecordError(err)
	span.SetStatus(codes.Error, msg)

	var serviceErr error
	switch {
	case errors.Is(err, repository.ErrNotFound):
		serviceErr = ErrNotFound
	case errors.Is(err, repository.ErrAlreadyExists):
		serviceErr = ErrAlreadyExists
	case errors.Is(err, repository.ErrConstraintViolated), errors.Is(err, repository.ErrScheduleIntersection):
		serviceErr = ErrConstraintViolated
	case errors.Is(err, repository.ErrInvalidData):
		serviceErr = ErrInvalidData
	default:
		serviceErr = ErrInternal
	}

	return fmt.Errorf("%w: %w", serviceErr, err)
}
