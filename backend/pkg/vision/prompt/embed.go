// Package prompt holds the embedded system prompt for the vision package.
package prompt

import _ "embed"

// SystemPrompt is the default system prompt sent to the vision model.
// It asks the model to return structured JSON matching the Response schema.
//
//go:embed prompt.md
var SystemPrompt string
