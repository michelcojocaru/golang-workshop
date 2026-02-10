// Package main is the entry point for the Interest Service.
// It initializes OpenTelemetry, registers instrumented routes, and starts the HTTP server.
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/exporters/prometheus"
	otelmetric "go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/propagation"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.24.0"
	"go.opentelemetry.io/otel/trace"

	promhttp "github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/michelcojocaru/piggybank-interest-service/internal/interest"
)

// ============================================
// TELEMETRY GLOBALS
// ============================================

var (
	tracer          trace.Tracer
	requestCounter  otelmetric.Int64Counter
	requestDuration otelmetric.Float64Histogram
	activeRequests  otelmetric.Int64UpDownCounter
	errorCounter    otelmetric.Int64Counter
)

// ============================================
// TELEMETRY SETUP
// ============================================

func initTelemetry() (func(context.Context) error, error) {
	ctx := context.Background()

	// Create resource with service metadata
	res, err := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceName("interest-service"),
			semconv.ServiceVersion("1.0.0"),
			attribute.String("environment", "development"),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create resource: %w", err)
	}

	// === TRACES: OTLP HTTP exporter (optional - only if collector is running) ===
	// Try to create trace exporter, but don't fail if collector is not available
	traceExporter, err := otlptracehttp.New(ctx,
		otlptracehttp.WithEndpoint("localhost:4318"),
		otlptracehttp.WithInsecure(),
	)

	var tracerProvider *sdktrace.TracerProvider
	if err == nil {
		// Collector is available, set up tracing
		tracerProvider = sdktrace.NewTracerProvider(
			sdktrace.WithBatcher(traceExporter),
			sdktrace.WithResource(res),
			sdktrace.WithSampler(sdktrace.AlwaysSample()),
		)
		otel.SetTracerProvider(tracerProvider)
		log.Println("✓ Trace exporter initialized (sending to localhost:4318)")
	} else {
		// No collector available, use no-op tracer
		tracerProvider = sdktrace.NewTracerProvider(
			sdktrace.WithResource(res),
			sdktrace.WithSampler(sdktrace.NeverSample()),
		)
		otel.SetTracerProvider(tracerProvider)
		log.Println("⚠ Trace collector not available - traces disabled (metrics still work)")
	}

	otel.SetTextMapPropagator(propagation.TraceContext{})
	tracer = otel.Tracer("interest-service")

	// === METRICS: Prometheus exporter ===
	promExporter, err := prometheus.New()
	if err != nil {
		return nil, fmt.Errorf("failed to create prometheus exporter: %w", err)
	}

	meterProvider := sdkmetric.NewMeterProvider(
		sdkmetric.WithResource(res),
		sdkmetric.WithReader(promExporter),
	)
	otel.SetMeterProvider(meterProvider)

	meter := otel.Meter("interest-service")

	// Create metric instruments
	requestCounter, err = meter.Int64Counter("http_requests_total",
		otelmetric.WithDescription("Total number of HTTP requests"),
		otelmetric.WithUnit("{request}"),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create request counter: %w", err)
	}

	requestDuration, err = meter.Float64Histogram("http_request_duration_seconds",
		otelmetric.WithDescription("HTTP request duration in seconds"),
		otelmetric.WithUnit("s"),
		otelmetric.WithExplicitBucketBoundaries(0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1.0),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create duration histogram: %w", err)
	}

	activeRequests, err = meter.Int64UpDownCounter("http_active_requests",
		otelmetric.WithDescription("Number of active HTTP requests"),
		otelmetric.WithUnit("{request}"),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create active requests counter: %w", err)
	}

	errorCounter, err = meter.Int64Counter("http_errors_total",
		otelmetric.WithDescription("Total number of HTTP errors"),
		otelmetric.WithUnit("{error}"),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create error counter: %w", err)
	}

	// Return shutdown function
	shutdown := func(ctx context.Context) error {
		var errs []error
		if tracerProvider != nil {
			if err := tracerProvider.Shutdown(ctx); err != nil {
				errs = append(errs, err)
			}
		}
		if err := meterProvider.Shutdown(ctx); err != nil {
			errs = append(errs, err)
		}
		if len(errs) > 0 {
			return fmt.Errorf("shutdown errors: %v", errs)
		}
		return nil
	}

	return shutdown, nil
}

// ============================================
// TELEMETRY MIDDLEWARE
// ============================================

// telemetryMiddleware wraps an HTTP handler with tracing and metrics collection.
// It creates a parent span for each request, tracks active requests,
// and records request count, duration, and error metrics.
func telemetryMiddleware(handler http.HandlerFunc, route string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, span := tracer.Start(r.Context(), fmt.Sprintf("%s %s", r.Method, route),
			trace.WithAttributes(
				semconv.HTTPMethod(r.Method),
				semconv.HTTPRoute(route),
				attribute.String("http.url", r.URL.String()),
			),
		)
		defer span.End()

		// Track active requests
		attrs := otelmetric.WithAttributes(
			attribute.String("method", r.Method),
			attribute.String("route", route),
		)
		activeRequests.Add(ctx, 1, attrs)
		defer activeRequests.Add(ctx, -1, attrs)

		// Wrap response writer to capture status code
		wrapped := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		start := time.Now()

		// Call the actual handler with instrumented context
		handler(wrapped, r.WithContext(ctx))

		duration := time.Since(start).Seconds()

		// Record metrics
		metricAttrs := otelmetric.WithAttributes(
			attribute.String("method", r.Method),
			attribute.String("route", route),
			attribute.Int("status", wrapped.status),
		)
		requestCounter.Add(ctx, 1, metricAttrs)
		requestDuration.Record(ctx, duration, metricAttrs)

		// Record errors
		if wrapped.status >= 400 {
			errorCounter.Add(ctx, 1, metricAttrs)
			span.SetAttributes(attribute.Bool("error", true))
		}

		// Add response attributes to span
		span.SetAttributes(
			semconv.HTTPStatusCode(wrapped.status),
			attribute.Float64("http.duration_seconds", duration),
		)
	}
}

// statusWriter wraps http.ResponseWriter to capture the HTTP status code
type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

// ============================================
// MAIN - Entry point
// ============================================

func main() {
	// Initialize OpenTelemetry (traces + metrics)
	shutdown, err := initTelemetry()
	if err != nil {
		log.Printf("WARNING: Failed to initialize telemetry: %v", err)
		log.Println("Service will run without telemetry. Start an OTLP collector for full observability.")
	}
	if shutdown != nil {
		defer func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if err := shutdown(ctx); err != nil {
				log.Printf("Error shutting down telemetry: %v", err)
			}
		}()
	}

	// Register instrumented routes (middleware wraps original handlers)
	http.HandleFunc("/health", telemetryMiddleware(interest.HandleHealth, "/health"))
	http.HandleFunc("/api/v1/policies", telemetryMiddleware(interest.HandlePolicies, "/api/v1/policies"))
	http.HandleFunc("/api/v1/policies/", telemetryMiddleware(interest.HandlePolicyByID, "/api/v1/policies/{id}"))
	http.HandleFunc("/api/v1/calculate", telemetryMiddleware(interest.HandleCalculate, "/api/v1/calculate"))

	// Prometheus metrics endpoint
	http.Handle("/metrics", promhttp.Handler())

	// Print startup message
	fmt.Println("==============================================")
	fmt.Println("  The Piggy Bank - Interest Service")
	fmt.Println("   (with OpenTelemetry Instrumentation)")
	fmt.Println("==============================================")
	fmt.Println()
	fmt.Println("Server running on http://localhost:8080")
	fmt.Println()
	fmt.Println("Endpoints:")
	fmt.Println("  GET    /health              - Health check")
	fmt.Println("  GET    /api/v1/policies     - Get all policies")
	fmt.Println("  POST   /api/v1/policies     - Create policy")
	fmt.Println("  GET    /api/v1/policies/ID  - Get policy by ID")
	fmt.Println("  PUT    /api/v1/policies/ID  - Update policy")
	fmt.Println("  DELETE /api/v1/policies/ID  - Delete policy")
	fmt.Println("  POST   /api/v1/calculate    - Calculate interest")
	fmt.Println()
	fmt.Println("Telemetry:")
	fmt.Println("  GET    /metrics              - Prometheus metrics")
	fmt.Println("  OTLP   localhost:4318        - Trace export endpoint")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")
	fmt.Println("==============================================")

	// Configure HTTP server with timeouts and limits
	server := &http.Server{
		Addr:         ":8080",
		Handler:      nil, // Use default ServeMux
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
		MaxHeaderBytes: 1 << 20, // 1 MB
	}

	// Start the server on port 8080
	log.Fatal(server.ListenAndServe())
}
