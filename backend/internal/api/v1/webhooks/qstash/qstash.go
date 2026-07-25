// Package qstash receives QStash callbacks: QStash delivers a queued email job
// back here (signature-verified) and this handler performs the actual send.
package qstash

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/prasanga/ai-gateway/internal/api/v1/core"
	"github.com/prasanga/ai-gateway/pkg/httpx"
	"github.com/prasanga/ai-gateway/pkg/upstash"
)

const maxBody = 1 << 20 // 1 MiB

type Handlers struct{ *core.Deps }

func New(d *core.Deps) Handlers { return Handlers{d} }

// SendEmail is the QStash callback: verify the Upstash-Signature, then send the
// queued email. A 5xx tells QStash to retry; 200 "OK" acks delivery.
func (h Handlers) SendEmail(w http.ResponseWriter, r *http.Request) {
	if h.QStashVerifier == nil || h.Emailer == nil {
		httpx.WriteError(w, http.StatusServiceUnavailable, "unavailable", "email queue not configured")
		return
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, maxBody))
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "could not read body")
		return
	}
	if err := h.QStashVerifier.Verify(r.Header.Get("Upstash-Signature"), raw); err != nil {
		httpx.WriteError(w, http.StatusUnauthorized, "invalid_signature", "signature mismatch")
		return
	}
	var job upstash.EmailJob
	if err := json.Unmarshal(raw, &job); err != nil || job.To == "" {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "unparseable job")
		return
	}
	if err := h.Emailer.Send(r.Context(), job.To, job.Subject, job.HTML); err != nil {
		h.Logger.Warn("qstash email send failed", "error", err)
		httpx.WriteError(w, http.StatusInternalServerError, "send_failed", "email send failed")
		return
	}
	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("OK"))
}
