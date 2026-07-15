// Package fixtures holds reusable sample payloads for tests.
package fixtures

// ValidMessageRequest is a well-formed Anthropic-style /messages body.
func ValidMessageRequest(model string) map[string]any {
	return map[string]any{
		"model":      model,
		"max_tokens": 128,
		"messages": []map[string]any{
			{"role": "user", "content": "Hello, gateway."},
		},
	}
}

// MessageRequestWithBlocks uses the array content-block form.
func MessageRequestWithBlocks(model string) map[string]any {
	return map[string]any{
		"model":      model,
		"max_tokens": 128,
		"system":     "You are helpful.",
		"messages": []map[string]any{
			{"role": "user", "content": []map[string]any{
				{"type": "text", "text": "Part one. "},
				{"type": "text", "text": "Part two."},
			}},
		},
	}
}

// Registration returns a register payload.
func Registration(email string) map[string]any {
	return map[string]any{"email": email, "password": "password123", "name": "Test User"}
}

// MalformedJSON is a body that is not valid JSON.
const MalformedJSON = `{"email": "x@y.z", "password": `

// SQLInjectionEmail is a classic injection probe used to prove parameterized queries.
const SQLInjectionEmail = "robert'); DROP TABLE users;--@test.local"
