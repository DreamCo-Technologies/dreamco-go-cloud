package gateway

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	EnvelopeSchema    = "dreamco.buddy_envelope.v1"
	maxTaskIDBytes    = 128
	maxObjectiveBytes = 8000
	maxInputFields    = 64
	maxEnvelopeAge    = 15 * time.Minute
	maxFutureSkew     = 5 * time.Minute
)

type Envelope struct {
	Schema           string         `json:"schema"`
	TaskID           string         `json:"task_id"`
	TargetRepository string         `json:"target_repository"`
	Objective        string         `json:"objective"`
	IssuedAt         string         `json:"issued_at"`
	Inputs           map[string]any `json:"inputs"`
	Signature        string         `json:"signature"`
}

func canonical(e Envelope) ([]byte, error) {
	payload := map[string]any{
		"inputs":            e.Inputs,
		"issued_at":         e.IssuedAt,
		"objective":         e.Objective,
		"schema":            e.Schema,
		"target_repository": e.TargetRepository,
		"task_id":           e.TaskID,
	}
	return json.Marshal(payload)
}

func Sign(e Envelope, key []byte) (string, error) {
	if len(key) < 32 {
		return "", errors.New("HMAC key must contain at least 32 bytes")
	}
	payload, err := canonical(e)
	if err != nil {
		return "", err
	}
	mac := hmac.New(sha256.New, key)
	if _, err := mac.Write(payload); err != nil {
		return "", err
	}
	return hex.EncodeToString(mac.Sum(nil)), nil
}

func Verify(e Envelope, key []byte, repository string) bool {
	return VerifyAt(e, key, repository, time.Now().UTC())
}

// VerifyAt makes freshness checks deterministic in tests and rejects stale or
// future-dated envelopes before they can enter the task intake queue.
func VerifyAt(e Envelope, key []byte, repository string, now time.Time) bool {
	if len(key) < 32 ||
		e.Schema != EnvelopeSchema ||
		strings.TrimSpace(repository) == "" ||
		e.TargetRepository != repository ||
		strings.TrimSpace(e.TaskID) == "" ||
		len(e.TaskID) > maxTaskIDBytes ||
		strings.TrimSpace(e.Objective) == "" ||
		len(e.Objective) > maxObjectiveBytes ||
		len(e.Inputs) > maxInputFields {
		return false
	}
	issuedAt, err := time.Parse(time.RFC3339, e.IssuedAt)
	if err != nil || issuedAt.After(now.Add(maxFutureSkew)) || now.Sub(issuedAt) > maxEnvelopeAge {
		return false
	}
	expectedHex, err := Sign(e, key)
	if err != nil {
		return false
	}
	expected, err := hex.DecodeString(expectedHex)
	if err != nil {
		return false
	}
	actual, err := hex.DecodeString(e.Signature)
	return err == nil && hmac.Equal(actual, expected)
}

func NewHandler(key []byte, repository string) http.Handler {
	configured := len(key) >= 32 && strings.TrimSpace(repository) != ""
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		if !configured {
			http.Error(w, "{\"status\":\"not_configured\"}", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ready_for_authenticated_intake"})
	})
	mux.HandleFunc("POST /api/v1/tasks", func(w http.ResponseWriter, r *http.Request) {
		if !configured {
			http.Error(w, "gateway not configured", http.StatusServiceUnavailable)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 8*1024)
		defer r.Body.Close()
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		var envelope Envelope
		if err := decoder.Decode(&envelope); err != nil {
			http.Error(w, "invalid envelope", http.StatusBadRequest)
			return
		}
		if err := decoder.Decode(&struct{}{}); err != io.EOF {
			http.Error(w, "trailing JSON content", http.StatusBadRequest)
			return
		}
		if !Verify(envelope, key, repository) {
			http.Error(w, "invalid or unauthorized Buddy envelope", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"task_id": envelope.TaskID,
			"status":  "ACCEPTED_NOT_EXECUTED",
		})
	})
	return mux
}
