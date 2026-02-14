package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"otel-demo/model"

	"github.com/gin-gonic/gin"
)

type contextKey string

type mockUserService struct {
	lastCtx context.Context
}

func (m *mockUserService) GetUserList(ctx context.Context) ([]*model.User, error) {
	m.lastCtx = ctx
	return []*model.User{}, nil
}

func TestGetUserListUsesRequestContext(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockService := &mockUserService{}
	srv := NewServer(mockService)

	engine := gin.New()
	srv.Start(engine)

	req := httptest.NewRequest(http.MethodGet, "/users/list", nil)
	const key contextKey = "request-id"
	req = req.WithContext(context.WithValue(req.Context(), key, "req-123"))
	recorder := httptest.NewRecorder()

	engine.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", recorder.Code)
	}

	if mockService.lastCtx == nil {
		t.Fatal("service context should not be nil")
	}

	if got := mockService.lastCtx.Value(key); got != "req-123" {
		t.Fatalf("expected request context value req-123, got %v", got)
	}

	var body map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("response should be valid json: %v", err)
	}
}
