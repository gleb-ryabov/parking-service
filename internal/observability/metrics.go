package observability

import (
	"context"
	"fmt"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
)

// NewMeterProvider creates and configures an OpenTelemetry MeterProvider.
func NewMeterProvider(ctx context.Context, serviceName string) (*sdkmetric.MeterProvider, error) {
	const op = "observability.NewMeterProvider"

	exporter, err := otlpmetrichttp.New(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: create OTLP metrics exporter: %w", op, err)
	}

	serviceResource := resource.NewWithAttributes("", attribute.String("service.name", serviceName))

	res, err := resource.Merge(resource.Default(), serviceResource)
	if err != nil {
		return nil, fmt.Errorf("%s: resource merge: %w", op, err)
	}

	mp := sdkmetric.NewMeterProvider(
		sdkmetric.WithReader(
			sdkmetric.NewPeriodicReader(exporter),
		),
		sdkmetric.WithResource(res),
	)

	return mp, nil
}
