package gateway

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func testKey() []byte {
	return []byte("0123456789abcdef0123456789abcdef")
}

func testEnvelope(now time.Time) Envelope {
	return Envelope{
		Schema:           EnvelopeSchema,
		TaskID:           "task-1",
		TargetRepository: "DreamCo-Technologies/dreamco-go-cloud",
		Objective:        "build a health endpoint",
		IssuedAt:         now.UTC().Format(time.RFC3339),
		Inputs:           map[string]any{},
	}
}

func TestHealthAndReadiness(t *testing.T) {
	handler := NewHandler(nil, "")
	health := httptest.NewRecorder()
	handler.ServeHTTP(health, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if health.Code != http.StatusOK {
		t.Fatalf("health status: %d", health.Code)
	}
	ready := httptest.NewRecorder()
	handler.ServeHTTP(ready, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	if ready.Code != http.StatusServiceUnavailable {
		t.Fatalf("readiness status: %d", ready.Code)
	}
}

func TestSignedTaskAcceptedButNotExecuted(t *testing.T) {
	now := time.Now().UTC()
	key := testKey()
	repository := "DreamCo-Technologies/dreamco-go-cloud"
	envelope := testEnvelope(now)
	signature, err := Sign(envelope, key)
	if err != nil {
		t.Fatal(err)
	}
	envelope.Signature = signature
	body, err := json.Marshal(envelope)
	if err != nil {
		t.Fatal(err)
	}
	recorder := httptest.NewRecorder()
	NewHandler(key, repository).ServeHTTP(
		recorder,
		httptest.NewRequest(http.MethodPost, "/api/v1/tasks", bytes.NewReader(body)),
	)
	if recorder.Code != http.StatusAccepted {
		t.Fatalf("status: %d body=%s", recorder.Code, recorder.Body.String())
	}
	if !strings.Contains(recorder.Body.String(), "ACCEPTED_NOT_EXECUTED") {
		t.Fatalf("response must not imply task execution: %s", recorder.Body.String())
	}
}

func TestWeakKeysAndStaleOrFutureEnvelopesAreRejected(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	envelope := testEnvelope(now)
	if _, err := Sign(envelope, []byte("short")); err == nil {
		t.Fatal("short HMAC key must be rejected")
	}
	key := testKey()
	signature, err := Sign(envelope, key)
	if err != nil {
		t.Fatal(err)
	}
	envelope.Signature = signature
	if !VerifyAt(envelope, key, envelope.TargetRepository, now) {
		t.Fatal("current signed envelope should verify")
	}
	if VerifyAt(envelope, key, envelope.TargetRepository, now.Add(16*time.Minute)) {
		t.Fatal("stale envelope must be rejected")
	}
	if VerifyAt(envelope, key, envelope.TargetRepository, now.Add(-6*time.Minute)) {
		t.Fatal("future-dated envelope must be rejected")
	}
}

func TestWrongSignatureAndRepositoryAreRejected(t *testing.T) {
	now := time.Now().UTC()
	key := testKey()
	envelope := testEnvelope(now)
	signature, err := Sign(envelope, key)
	if err != nil {
		t.Fatal(err)
	}
	envelope.Signature = signature
	if Verify(envelope, key, "DreamCo-Technologies/other-repo") {
		t.Fatal("wrong repository must be rejected")
	}
	envelope.Signature = "00"
	if Verify(envelope, key, envelope.TargetRepository) {
		t.Fatal("wrong signature must be rejected")
	}
}

func TestRequestBodyAndJSONAreBounded(t *testing.T) {
	key := testKey()
	repository := "DreamCo-Technologies/dreamco-go-cloud"
	handler := NewHandler(key, repository)
	oversized := strings.NewReader(strings.Repeat("x", 9*1024))
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/api/v1/tasks", oversized))
	if recorder.Code != http.StatusBadRequest && recorder.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized request status: %d", recorder.Code)
	}
	unknownField := `{"schema":"dreamco.buddy_envelope.v1","unexpected":true}`
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/api/v1/tasks", strings.NewReader(unknownField)))
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("unknown JSON field status: %d", recorder.Code)
	}
}
