package models

import (
	"encoding/json"
	"time"
)

// Setting is a configurable platform setting (admin-editable).
type Setting struct {
	Key         string          `json:"key"`
	Value       json.RawMessage `json:"value"`
	Description *string         `json:"description,omitempty"`
	UpdatedAt   time.Time       `json:"updated_at"`
}
