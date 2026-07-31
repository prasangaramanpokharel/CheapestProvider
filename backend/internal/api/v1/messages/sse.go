package messages

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"sync"

	"github.com/prasanga/ai-gateway/pkg/httpx"
)

var (
	wordSplitRe   *regexp.Regexp
	wordSplitOnce sync.Once
)

// wordChunks splits text into word-sized chunks (each word plus trailing
// whitespace) so SSE writers can emit multiple content deltas for a natural
// token-by-token appearance.
func wordChunks(text string) []string {
	wordSplitOnce.Do(func() {
		wordSplitRe = regexp.MustCompile(`\S+\s*`)
	})
	return wordSplitRe.FindAllString(text, -1)
}

// prepareSSE sets streaming headers and returns the flusher.
func prepareSSE(w http.ResponseWriter) (http.Flusher, bool) {
	f, ok := w.(http.Flusher)
	if !ok {
		httpx.WriteError(w, http.StatusInternalServerError, "internal_error", "streaming unsupported")
		return nil, false
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	// nginx and similar proxies buffer the whole synthetic stream into one
	// lump without this, defeating per-word delta emission.
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	return f, true
}

// toolCallID falls back to a synthetic id so clients can always correlate a
// tool result with its call, even when the upstream omits one.
func toolCallID(id string, i int) string {
	if id != "" {
		return id
	}
	return fmt.Sprintf("call_gw_%d", i)
}

// toolArgs normalizes tool-call arguments to a valid JSON object literal. An
// upstream that emits empty or malformed arguments would otherwise break the
// response encoding (Anthropic embeds them as raw JSON) or hand the agent
// unparseable input, which surfaces as a tool failure.
func toolArgs(args string) string {
	if json.Valid([]byte(args)) && len(args) > 0 && args[0] == '{' {
		return args
	}
	return "{}"
}

// sseEvent writes a named SSE event, skipping it if the payload cannot be
// marshalled: the status code is already committed, so a malformed event is
// worse than a missing one.
func sseEvent(w http.ResponseWriter, f http.Flusher, event string, v any) {
	b, err := json.Marshal(v)
	if err != nil {
		return
	}
	fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, b)
	f.Flush()
}

// sseData writes a bare `data:` SSE frame, used by the OpenAI chunk protocol.
func sseData(w http.ResponseWriter, f http.Flusher, v any) {
	b, err := json.Marshal(v)
	if err != nil {
		return
	}
	fmt.Fprintf(w, "data: %s\n\n", b)
	f.Flush()
}
