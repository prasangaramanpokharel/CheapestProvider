// Package upstash integrates QStash, Upstash's HTTP message queue: PublishEmail
// hands an email job to QStash, which then calls back our webhook (with retries)
// to actually send it. Verifier authenticates those callbacks.
package upstash

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/prasanga/ai-gateway/pkg/httpx"
)

// EmailJob is the self-contained payload published to QStash and echoed back to
// the webhook verbatim, so the receiver needs no database lookup.
type EmailJob struct {
	To      string `json:"to"`
	Subject string `json:"subject"`
	HTML    string `json:"html"`
}

// Client publishes jobs to QStash for delivery to the callback URL.
type Client struct {
	baseURL    string
	token      string
	callback   string
	httpClient *http.Client
}

// New builds a Client. baseURL is the QStash host, token authorizes publishing,
// and callback is the fully-qualified URL QStash will POST each job to.
func New(baseURL, token, callback string) *Client {
	return &Client{
		baseURL:    strings.TrimRight(baseURL, "/"),
		token:      token,
		callback:   callback,
		httpClient: httpx.Client(15 * time.Second),
	}
}

// PublishEmail enqueues an email job. QStash forwards the JSON body to the
// callback URL and retries on non-2xx responses from it.
func (c *Client) PublishEmail(ctx context.Context, job EmailJob) error {
	body, err := json.Marshal(job)
	if err != nil {
		return fmt.Errorf("upstash: marshal job: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.baseURL+"/v2/publish/"+c.callback, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("upstash: build request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("upstash: publish: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<10))
		return fmt.Errorf("upstash: publish status %d: %s", resp.StatusCode, msg)
	}
	return nil
}
