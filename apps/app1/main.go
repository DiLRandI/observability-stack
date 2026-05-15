package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.21.0"
)

const serviceName = "app1"

func main() {
	ctx := context.Background()
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("service", serviceName)

	tp, err := initTracer(ctx)
	if err != nil {
		log.Fatalf("failed to initialize OpenTelemetry: %v", err)
	}
	defer func() {
		if err := tp.Shutdown(ctx); err != nil {
			logger.Error("error shutting down tracer provider", "error", err)
		}
	}()

	metrics := initMetrics()
	tracer := otel.Tracer(serviceName)
	client := &http.Client{Timeout: 3 * time.Second}
	backendURL := getenv("APP2_URL", "http://app2:8080/generate")

	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.Handler())
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		ctx, span := tracer.Start(r.Context(), "app1.handle_request")
		defer span.End()

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, backendURL, nil)
		if err != nil {
			writeError(w, logger, metrics.requests, "/", http.StatusInternalServerError, "create backend request", err)
			span.RecordError(err)
			return
		}
		otel.GetTextMapPropagator().Inject(ctx, propagation.HeaderCarrier(req.Header))

		backendStatus := "error"
		resp, err := client.Do(req)
		if err != nil {
			metrics.backendCalls.WithLabelValues(backendStatus).Inc()
			writeError(w, logger, metrics.requests, "/", http.StatusBadGateway, "call app2", err)
			span.RecordError(err)
			return
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			metrics.backendCalls.WithLabelValues(backendStatus).Inc()
			writeError(w, logger, metrics.requests, "/", http.StatusBadGateway, "read app2 response", err)
			span.RecordError(err)
			return
		}
		backendStatus = strconv.Itoa(resp.StatusCode)
		metrics.backendCalls.WithLabelValues(backendStatus).Inc()
		span.SetAttributes(attribute.String("app2.status", backendStatus))

		if resp.StatusCode >= http.StatusBadRequest {
			err := fmt.Errorf("app2 returned %s", backendStatus)
			writeError(w, logger, metrics.requests, "/", http.StatusBadGateway, strings.TrimSpace(string(body)), err)
			span.RecordError(err)
			return
		}

		value := strings.TrimSpace(string(body))
		logger.Info("handled frontend request", "route", "/", "app2_value", value, "trace_id", span.SpanContext().TraceID().String())
		metrics.requests.WithLabelValues("/", http.MethodGet, strconv.Itoa(http.StatusOK)).Inc()
		fmt.Fprintf(w, "app1 received random value from app2: %s\n", value)
	})

	addr := ":" + getenv("PORT", "8080")
	logger.Info("starting HTTP server", "addr", addr, "app2_url", backendURL)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("HTTP server error: %v", err)
	}
}

type appMetrics struct {
	requests     *prometheus.CounterVec
	backendCalls *prometheus.CounterVec
}

func initMetrics() appMetrics {
	labels := prometheus.Labels{"service": serviceName}
	requests := prometheus.NewCounterVec(prometheus.CounterOpts{
		Name:        "app_requests_total",
		Help:        "Total number of HTTP requests received",
		ConstLabels: labels,
	}, []string{"route", "method", "status"})
	backendCalls := prometheus.NewCounterVec(prometheus.CounterOpts{
		Name:        "app_backend_calls_total",
		Help:        "Total app1 to app2 calls",
		ConstLabels: labels,
	}, []string{"status"})
	prometheus.MustRegister(requests, backendCalls)
	return appMetrics{requests: requests, backendCalls: backendCalls}
}

func initTracer(ctx context.Context) (*sdktrace.TracerProvider, error) {
	exp, err := otlptracegrpc.New(ctx,
		otlptracegrpc.WithEndpoint(getenv("OTEL_EXPORTER_OTLP_ENDPOINT", "alloy:4317")),
		otlptracegrpc.WithInsecure(),
	)
	if err != nil {
		return nil, err
	}
	res, err := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceNameKey.String(serviceName),
			semconv.ServiceVersionKey.String("1.0.0"),
		),
	)
	if err != nil {
		return nil, err
	}
	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exp),
		sdktrace.WithResource(res),
	)
	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.TraceContext{})
	return tp, nil
}

func writeError(w http.ResponseWriter, logger *slog.Logger, requests *prometheus.CounterVec, route string, status int, operation string, err error) {
	logger.Error("request failed", "operation", operation, "status", status, "error", err)
	requests.WithLabelValues(route, http.MethodGet, strconv.Itoa(status)).Inc()
	http.Error(w, operation, status)
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
