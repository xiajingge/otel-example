package server

import (
	"context"
	"sync"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
	noopmetric "go.opentelemetry.io/otel/metric/noop"
	"go.opentelemetry.io/otel/trace"
)

var (
	requestCounterOnce sync.Once
	requestCounter     metric.Int64Counter
)

func startGetUserListSpan(ctx context.Context, method, route string) (context.Context, trace.Span) {
	ctx, span := otel.Tracer("otel-demo-server").Start(ctx, "GetUserList")
	span.SetAttributes(
		attribute.String("http.method", method),
		attribute.String("http.route", route),
	)
	return ctx, span
}

func recordUserListRequest(ctx context.Context, method, route string) {
	getRequestCounter().Add(
		ctx,
		1,
		metric.WithAttributes(
			attribute.String("http.method", method),
			attribute.String("http.route", route),
		),
	)
}

func markGetUserListSpanError(span trace.Span, err error) {
	span.RecordError(err)
	span.SetStatus(codes.Error, "get user list failed")
}

func markGetUserListSpanSuccess(span trace.Span) {
	span.SetStatus(codes.Ok, "success")
}

func getRequestCounter() metric.Int64Counter {
	requestCounterOnce.Do(func() {
		meter := otel.Meter("otel-demo-meter")
		counter, err := meter.Int64Counter(
			"request_count",
			metric.WithDescription("Number of /users/list requests"),
		)
		if err != nil {
			noopMeter := noopmetric.NewMeterProvider().Meter("otel-demo-meter")
			counter, _ = noopMeter.Int64Counter("request_count")
		}
		requestCounter = counter
	})
	return requestCounter
}
