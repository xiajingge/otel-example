package dao

import (
	"context"
	"testing"

	"otel-demo/model"

	"github.com/glebarez/sqlite"
	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"gorm.io/gorm"
)

func TestGetUserListCreatesSpan(t *testing.T) {
	spanRecorder := tracetest.NewSpanRecorder()
	tracerProvider := sdktrace.NewTracerProvider()
	tracerProvider.RegisterSpanProcessor(spanRecorder)

	previousProvider := otel.GetTracerProvider()
	otel.SetTracerProvider(tracerProvider)
	defer otel.SetTracerProvider(previousProvider)
	defer func() {
		_ = tracerProvider.Shutdown(context.Background())
	}()

	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite db failed: %v", err)
	}
	if err := db.AutoMigrate(&model.User{}); err != nil {
		t.Fatalf("auto migrate failed: %v", err)
	}
	if err := db.Create(&model.User{Name: "alice"}).Error; err != nil {
		t.Fatalf("seed user failed: %v", err)
	}

	userDAO := NewUserDAO(db)
	users, err := userDAO.GetUserList(context.Background())
	if err != nil {
		t.Fatalf("GetUserList returned error: %v", err)
	}
	if len(users) != 1 {
		t.Fatalf("expected 1 user, got %d", len(users))
	}

	spans := spanRecorder.Ended()
	if len(spans) == 0 {
		t.Fatal("expected at least one span from dao query")
	}
	if spans[0].Name() != "UserDAO.GetUserList" {
		t.Fatalf("expected span name UserDAO.GetUserList, got %s", spans[0].Name())
	}
}
