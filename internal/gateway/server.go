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
)

type Envelope struct {
	Schema string \`json:"schema"\`
	TaskID string \`json:"task_id"\`
	TargetRepository string \`json:"target_repository"\`
	Objective string \`json:"objective"\`
	IssuedAt string \`json:"issued_at"\`
	Inputs map[string]any \`json:"inputs"\`
	Signature string \`json:"signature"\`
}

func canonical(e Envelope) ([]byte, error) {
	payload := map[string]any{
		"inputs": e.Inputs,
		"issued_at": e.IssuedAt,
		"objective": e.Objective,
		"schema": e.Schema,
		"target_repository": e.TargetRepository,
		"task_id": e.TaskID,
	}
	return json.Marshal(payload)
}

func Sign(e Envelope, key []byte) (string, error) {
	if len(key) == 0 { return "", errors.New("HMAC key required") }
	b, err := canonical(e)
	if err != nil { return "", err }
	m := hmac.New(sha256.New, key)
	_, _ = m.Write(b)
	return hex.EncodeToString(m.Sum(nil)), nil
}

func Verify(e Envelope, key []byte, repository string) bool {
	if len(key) == 0 || e.Schema != "dreamco.buddy_envelope.v1" || e.TargetRepository != repository || strings.TrimSpace(e.TaskID) == "" || strings.TrimSpace(e.Objective) == "" || len(e.Objective) > 8000 { return false }
	expected, err := Sign(e, key)
	if err != nil { return false }
	got, err := hex.DecodeString(e.Signature)
	return err == nil && hmac.Equal(got, mustDecode(expected))
}

func mustDecode(v string) []byte {
	b, _ := hex.DecodeString(v)
	return b
}

func NewHandler(key []byte, repository string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		if len(key) == 0 || strings.TrimSpace(repository) == "" {
			http.Error(w, "{\"status\":\"not_configured\"}", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ready_for_authenticated_intake"})
	})
	mux.HandleFunc("POST /api/v1/tasks", func(w http.ResponseWriter, r *http.Request) {
		if len(key) == 0 || repository == "" {
			http.Error(w, "gateway not configured", http.StatusServiceUnavailable)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 8*1024)
		defer r.Body.Close()
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		var e Envelope
		if err := dec.Decode(&e); err != nil {
			http.Error(w, "invalid envelope", http.StatusBadRequest)
			return
		}
		if err := dec.Decode(&struct{}{}); err != io.EOF {
			http.Error(w, "trailing JSON content", http.StatusBadRequest)
			return
		}
		if !Verify(e, key, repository) {
			http.Error(w, "invalid or unauthorized Buddy envelope", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		_ = json.NewEncoder(w).Encode(map[string]string{"task_id": e.TaskID, "status": "ACCEPTED_NOT_EXECUTED"})
	})
	return mux
}
