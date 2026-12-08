package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

func TestZapLoggerAndRecoverer(t *testing.T) {
	core, recorded := observer.New(zap.InfoLevel)
	log := zap.New(core)

	okHandler := ZapLogger(log)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte("created"))
	}))

	req := httptest.NewRequest(http.MethodPost, "/api/projects?search=villa", nil)
	rec := httptest.NewRecorder()
	okHandler.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}
	if recorded.Len() != 1 {
		t.Fatalf("expected 1 zap log entry, got %d", recorded.Len())
	}
	entry := recorded.All()[0]
	ctxMap := entry.ContextMap()
	if ctxMap["method"] != "POST" || ctxMap["path"] != "/api/projects" || ctxMap["status"] != int64(201) {
		t.Fatalf("unexpected zap log fields: %+v", ctxMap)
	}

	panicHandler := ZapLogger(log)(ZapRecoverer(log)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("boom")
	})))
	rec2 := httptest.NewRecorder()
	panicHandler.ServeHTTP(rec2, httptest.NewRequest(http.MethodGet, "/api/boom", nil))
	if rec2.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 from ZapRecoverer, got %d", rec2.Code)
	}
}
