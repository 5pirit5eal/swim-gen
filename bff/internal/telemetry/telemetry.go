// Package telemetry initializes OpenTelemetry tracing with the Cloud Trace exporter.
package telemetry

import (
	"context"
	"fmt"
	"os"
	"strings"

	//nolint:staticcheck // Cloud Trace exporter is deprecated upstream, archived after 2027-01; migrating needs an OTLP collector for both services.
	texporter "github.com/GoogleCloudPlatform/opentelemetry-operations-go/exporter/trace"
	gcpdetector "go.opentelemetry.io/contrib/detectors/gcp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.43.0"
)

// Options configures the tracer provider.
type Options struct {
	// ServiceName is reported as the service.name resource attribute.
	ServiceName string
	// ProjectID selects the Cloud project for the exporter; empty uses Application
	// Default Credentials detection.
	ProjectID string
	// SamplerArg is the sampling ratio in [0, 1].
	SamplerArg float64
}

// Init sets up the tracer provider and returns a function that flushes and stops
// the exporter. No OTLP endpoint is needed: the exporter calls the Cloud Trace API
// directly.
//
//nolint:staticcheck // See the import note: the exporter is deprecated but still the only direct Cloud Trace path.
func Init(ctx context.Context, options Options) (func(context.Context) error, error) {
	// OTEL_SDK_DISABLED is the OpenTelemetry standard opt-out: local runs and
	// tests that cannot reach Cloud Trace keep a quiet startup.
	if strings.EqualFold(os.Getenv("OTEL_SDK_DISABLED"), "true") {
		return func(context.Context) error { return nil }, nil
	}

	exporterOptions := []texporter.Option{}
	if options.ProjectID != "" {
		exporterOptions = append(exporterOptions, texporter.WithProjectID(options.ProjectID))
	}

	exporter, err := texporter.New(exporterOptions...)
	if err != nil {
		return nil, fmt.Errorf("creating Cloud Trace exporter: %w", err)
	}

	res, err := resource.New(ctx,
		resource.WithDetectors(gcpdetector.NewDetector()),
		resource.WithTelemetrySDK(),
		resource.WithAttributes(semconv.ServiceName(options.ServiceName)),
	)
	if err != nil {
		return nil, fmt.Errorf("creating resource: %w", err)
	}

	provider := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(res),
		sdktrace.WithSampler(sdktrace.ParentBased(sdktrace.TraceIDRatioBased(options.SamplerArg))),
	)

	otel.SetTracerProvider(provider)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	return provider.Shutdown, nil
}
