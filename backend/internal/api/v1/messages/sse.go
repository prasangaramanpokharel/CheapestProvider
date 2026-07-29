package messages

import (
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
	w.WriteHeader(http.StatusOK)
	return f, true
}
