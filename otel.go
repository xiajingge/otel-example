package main

import (
	"context"
	"log"
	"time"

	"github.com/xiajingge/observability"
)

const (
	otelServiceName    = "otel-demo"
	otelServiceVersion = "v0.0.1"
	otelCollectorAddr  = "localhost:4317"
)

func initOTel(ctx context.Context) (*observability.OTelProvider, error) {
	cfg := observability.NewObservabilityConfig(
		otelServiceName,
		otelServiceVersion,
		otelCollectorAddr,
	)

	return observability.NewOTelProvider(ctx, cfg)
}

func shutdownOTel(provider *observability.OTelProvider) {
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := provider.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown otel provider failed: %v", err)
	}
}
