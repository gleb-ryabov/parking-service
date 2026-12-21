package app

import (
	"context"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"go.opentelemetry.io/otel"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"

	grpcapp "parking/internal/app/grpc"
	httpapp "parking/internal/app/http"
	"parking/internal/config"
	parkingHandler "parking/internal/http/handler/parking"
	scheduleHandler "parking/internal/http/handler/schedule"
	"parking/internal/http/router"
	"parking/internal/observability"
	parkingRepo "parking/internal/repository/parking/gorm"
	scheduleRepo "parking/internal/repository/schedule/gorm"
	sessionRepo "parking/internal/repository/session/gorm"
	parkingService "parking/internal/service/parking"
	scheduleService "parking/internal/service/schedule"
	sessionService "parking/internal/service/session"
	"parking/internal/storage/postgres"
	"parking/pkg/logger"
)

const (
	defaultTimeoutStopApp = time.Second * 30
	serviceName           = "parking-service"
)

// App is struct for instant application.
type App struct {
	log            *zerolog.Logger
	httpApp        *httpapp.App
	grpcApp        *grpcapp.App
	tracerProvider *sdktrace.TracerProvider
	meterProvider  *sdkmetric.MeterProvider
}

// New creates instant application.
func New(ctx context.Context) *App {
	cfg := config.MustLoad()
	log.Info().Msg("configuration loaded")

	l := logger.NewLogger(
		cfg.Log.Level,
		cfg.Log.FileName,
		cfg.Log.MaxAge,
		cfg.Log.MaxBackups,
	)
	l.Info().Str("level", l.GetLevel().String()).Msg("logger initialized")

	tp, err := observability.NewTracerProvider(ctx, serviceName)
	if err != nil {
		l.Fatal().Err(err).Msg("failed to initialize tracer provider")
	}

	otel.SetTracerProvider(tp)
	l.Info().Msg("tracer provider initialized")

	mp, err := observability.NewMeterProvider(ctx, serviceName)
	if err != nil {
		l.Fatal().Err(err).Msg("failed to initialize meter provider")
	}

	otel.SetMeterProvider(mp)
	l.Info().Msg("meter provider initialized")

	db, err := postgres.New(ctx, l, cfg.DbURL)
	if err != nil {
		l.Fatal().Err(err).Msg("failed to connect db")
	}
	l.Info().Msg("db connected")

	sessionR := sessionRepo.New(db.DB)
	parkingR := parkingRepo.New(db.DB)
	scheduleR := scheduleRepo.New(db.DB)

	sessionS := sessionService.New(l, sessionR)
	parkingS := parkingService.New(l, parkingR)
	scheduleS := scheduleService.New(l, scheduleR)

	parkingH := parkingHandler.New(l, cfg.HTTP.Timeout, parkingS)
	scheduleH := scheduleHandler.New(l, cfg.HTTP.Timeout, scheduleS)

	grpcAppl := grpcapp.New(l, sessionS, cfg.GRPC.Port)
	httpAppl := httpapp.New(l, cfg.HTTP.Port)

	router.New(httpAppl.App, parkingH, scheduleH).Setup()

	return &App{
		log:            l,
		httpApp:        httpAppl,
		grpcApp:        grpcAppl,
		tracerProvider: tp,
		meterProvider:  mp,
	}
}

// MustRun starts application server or panic.
func (a *App) MustRun() {
	go a.grpcApp.MustRun()
	go a.httpApp.MustRun()

	a.log.Info().Msg("app is running")
}

// Stop finishes application gracefully.
func (a *App) Stop() {
	a.log.Info().Msg("shutdown signal received")

	ctx, cancel := context.WithTimeout(context.Background(), defaultTimeoutStopApp)
	defer cancel()

	if err := a.httpApp.Stop(ctx); err != nil {
		a.log.Error().Err(err).Msg("failed shutdown http server")
	}

	if err := a.grpcApp.Stop(ctx); err != nil {
		a.log.Error().Err(err).Msg("failed shutdown grpc server")
	}

	if err := a.tracerProvider.Shutdown(ctx); err != nil {
		a.log.Error().Err(err).Msg("failed shutdown tracer provider")
	}

	if err := a.meterProvider.Shutdown(ctx); err != nil {
		a.log.Error().Err(err).Msg("failed shutdown meter provider")
	}

	a.log.Info().Msg("app stopped")
}
