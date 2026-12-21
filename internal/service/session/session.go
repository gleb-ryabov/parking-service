package session

import (
	"context"
	"time"
	"uuid"

	"github.com/rs/zerolog"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"parking/internal/domain"
	svc "parking/internal/service"
)

// Repository defines data access operations for session.
type Repository interface {
	// CreateSession makes parking session in DB.
	CreateSession(ctx context.Context, session domain.Session) (*domain.Session, error)
	// CloseSession sets the exit time for a parking session.
	CloseSession(
		ctx context.Context,
		stateNumber string,
		closedAt time.Time,
		parkingID uuid.UUID,
	) (*domain.Session, error)
	// GetSessionsByCarNumber returns parking sessions by the car state number.
	GetSessionsByCarNumber(
		ctx context.Context,
		stateNumber string,
		parkingID uuid.UUID,
	) ([]domain.Session, error)
	// GetActiveSessionsByParking returns active parking sessions by the session ID.
	GetActiveSessionsByParking(ctx context.Context, parkingID uuid.UUID) ([]domain.Session, error)
	// GetPriceByCarInParking returns parking cost by state number and parking ID.
	GetPriceByCarInParking(
		ctx context.Context,
		stateNumber string,
		parkingID uuid.UUID,
	) (int64, error)
}

const serviceName = "parking/session"

// Attribute keys for span trace.
const (
	sessionIDAttributeKey          = "session.id"
	sessionParkingAttributeKey     = "session.parking_id"
	sessionStateNumberAttributeKey = "session.state_number"
)

// service provides business logic for session.
type service struct {
	logger      *zerolog.Logger
	sessionRepo Repository
	tracer      trace.Tracer
	metrics     *sessionMetrics
}

// New creates service for session.
func New(
	logger *zerolog.Logger,
	parkingRepo Repository,
) *service {
	metrics, err := newSessionMetrics()
	if err != nil {
		logger.Fatal().Err(err).Msg("failed create session metrics")
	}

	return &service{
		logger:      logger,
		sessionRepo: parkingRepo,
		tracer:      otel.Tracer(serviceName),
		metrics:     metrics,
	}
}

// OpenSession creates a parking session when a car enters the session.
func (s *service) OpenSession(
	ctx context.Context,
	stateNumber string,
	openedAt time.Time,
	parkingID uuid.UUID,
) (*domain.Session, error) {
	const op = "service.session.OpenSession"

	ctx, span := s.tracer.Start(ctx, op)
	defer span.End()

	id := uuid.New()

	span.SetAttributes(
		attribute.String(sessionIDAttributeKey, id.String()),
		attribute.String(sessionParkingAttributeKey, parkingID.String()),
		attribute.String(sessionStateNumberAttributeKey, stateNumber),
	)

	log := s.logger.With().
		Str("op", op).
		Str("session_id", id.String()).
		Str("state_number", stateNumber).
		Str("parking_id", parkingID.String()).
		Str("opened_at", openedAt.Format(time.RFC3339)).
		Logger()

	session := domain.Session{
		ID:          id,
		ParkingID:   parkingID,
		StateNumber: stateNumber,
		EnteredAt:   openedAt,
	}

	result, err := s.sessionRepo.CreateSession(ctx, session)
	if err != nil {
		return nil, svc.HandleError(err, &log, span, "failed to create parking session")
	}

	s.metrics.sessionStarted.Add(ctx, 1)

	log.Debug().Str("sessionID", result.ID.String()).Msg("parking session created")

	return result, nil
}

// CloseSession finishes a parking session when a car exits the session.
func (s *service) CloseSession(
	ctx context.Context,
	stateNumber string,
	closedAt time.Time,
	parkingID uuid.UUID,
) (*domain.Session, error) {
	const op = "service.session.CloseSession"

	ctx, span := s.tracer.Start(ctx, op)
	defer span.End()
	span.SetAttributes(
		attribute.String(sessionParkingAttributeKey, parkingID.String()),
		attribute.String(sessionStateNumberAttributeKey, stateNumber),
	)

	log := s.logger.With().
		Str("op", op).
		Str("state_number", stateNumber).
		Str("parking_id", parkingID.String()).
		Str("closed_at", closedAt.Format(time.RFC3339)).
		Logger()

	session, err := s.sessionRepo.CloseSession(ctx, stateNumber, closedAt, parkingID)
	if err != nil {
		return nil, svc.HandleError(err, &log, span, "failed to close parking session")
	}

	s.metrics.sessionClosed.Add(ctx, 1)

	duration := session.ExitedAt.Sub(session.EnteredAt)
	s.metrics.sessionDuration.Record(ctx, duration.Seconds())

	log.Debug().Str("session_id", session.ID.String()).Msg("parking session closed")

	return session, nil
}

// GetSessionsByCarNumber finds parking sessions by the car state number.
func (s *service) GetSessionsByCarNumber(
	ctx context.Context,
	stateNumber string,
	parkingID uuid.UUID,
) ([]domain.Session, error) {
	const op = "service.session.GetSessionsByCarNumber"

	ctx, span := s.tracer.Start(ctx, op)
	defer span.End()
	span.SetAttributes(
		attribute.String(sessionParkingAttributeKey, parkingID.String()),
		attribute.String(sessionStateNumberAttributeKey, stateNumber),
	)

	log := s.logger.With().
		Str("op", op).
		Str("state_number", stateNumber).
		Str("parking_id", parkingID.String()).
		Logger()

	sessions, err := s.sessionRepo.GetSessionsByCarNumber(ctx, stateNumber, parkingID)
	if err != nil {
		return nil, svc.HandleError(err, &log, span, "failed to get parking sessions")
	}

	log.Debug().Msg("parking sessions retrieved")

	return sessions, nil
}

// GetActiveSessionsByParking finds active parking sessions by the session ID.
func (s *service) GetActiveSessionsByParking(
	ctx context.Context,
	parkingID uuid.UUID,
) ([]domain.Session, error) {
	const op = "service.session.GetActiveSessionsByParking"

	ctx, span := s.tracer.Start(ctx, op)
	defer span.End()
	span.SetAttributes(
		attribute.String(sessionParkingAttributeKey, parkingID.String()),
	)

	log := s.logger.With().
		Str("op", op).
		Str("parking_id", parkingID.String()).
		Logger()

	sessions, err := s.sessionRepo.GetActiveSessionsByParking(ctx, parkingID)
	if err != nil {
		return nil, svc.HandleError(err, &log, span, "failed to get parking sessions")
	}

	log.Debug().Msg("parking sessions retrieved")

	return sessions, nil
}

// CalculatePrice calculates a session price.
func (s *service) CalculatePrice(ctx context.Context, stateNumber string, parkingID uuid.UUID) (int64, error) {
	const op = "service.session.CalculatePrice"

	ctx, span := s.tracer.Start(ctx, op)
	defer span.End()
	span.SetAttributes(
		attribute.String(sessionParkingAttributeKey, parkingID.String()),
		attribute.String(sessionStateNumberAttributeKey, stateNumber),
	)

	log := s.logger.With().
		Str("op", op).
		Str("state_number", stateNumber).
		Str("parking_id", parkingID.String()).
		Logger()

	cost, err := s.sessionRepo.GetPriceByCarInParking(ctx, stateNumber, parkingID)
	if err != nil {
		return 0, svc.HandleError(err, &log, span, "failed to calculate cost")
	}

	log.Debug().Msg("parking sessions calculated")

	return cost, nil
}
