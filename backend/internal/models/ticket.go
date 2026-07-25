package models

import "time"

// Ticket is a support request.
type Ticket struct {
	ID        string          `json:"id"`
	UserID    string          `json:"user_id"`
	Subject   string          `json:"subject"`
	Status    string          `json:"status"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
	Messages  []TicketMessage `json:"messages,omitempty"`
	// MessageCount is filled on list queries, where Messages is not loaded.
	MessageCount int `json:"message_count"`
}

// TicketMessage is one message/reply on a ticket.
type TicketMessage struct {
	ID           string    `json:"id"`
	TicketID     string    `json:"ticket_id"`
	AuthorUserID *string   `json:"author_user_id,omitempty"`
	Body         string    `json:"body"`
	IsStaff      bool      `json:"is_staff"`
	CreatedAt    time.Time `json:"created_at"`
}
