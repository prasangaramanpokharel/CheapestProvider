package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/prasanga/ai-gateway/internal/models"
)

// CreateTicket opens a ticket with its first message in one transaction.
func (s *Store) CreateTicket(ctx context.Context, userID, subject, body string) (models.Ticket, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return models.Ticket{}, err
	}
	defer tx.Rollback(ctx)

	var t models.Ticket
	t.UserID = userID
	t.Subject = subject
	if err := tx.QueryRow(ctx,
		`INSERT INTO tickets (user_id, subject) VALUES ($1, $2)
		 RETURNING id, status, created_at, updated_at`, userID, subject).
		Scan(&t.ID, &t.Status, &t.CreatedAt, &t.UpdatedAt); err != nil {
		return models.Ticket{}, err
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO ticket_messages (ticket_id, author_user_id, body, is_staff)
		 VALUES ($1, $2, $3, false)`, t.ID, userID, body); err != nil {
		return models.Ticket{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return models.Ticket{}, err
	}
	return t, nil
}

const ticketCols = `id, user_id, subject, status, created_at, updated_at`

// ticketListCols adds the message tally the list views show; the detail query
// loads the messages themselves instead.
const ticketListCols = ticketCols +
	`, (SELECT count(*) FROM ticket_messages tm WHERE tm.ticket_id = tickets.id)`

// ListUserTickets returns a user's tickets, newest first.
func (s *Store) ListUserTickets(ctx context.Context, userID string) ([]models.Ticket, error) {
	return s.queryTickets(ctx,
		`SELECT `+ticketListCols+` FROM tickets WHERE user_id = $1 ORDER BY created_at DESC`, userID)
}

// ListAllTickets returns every ticket (admin), newest first.
func (s *Store) ListAllTickets(ctx context.Context, limit, offset int) ([]models.Ticket, error) {
	limit, offset = clampPage(limit, offset)
	return s.queryTickets(ctx,
		`SELECT `+ticketListCols+` FROM tickets ORDER BY created_at DESC LIMIT $1 OFFSET $2`, limit, offset)
}

func (s *Store) queryTickets(ctx context.Context, sql string, args ...any) ([]models.Ticket, error) {
	rows, err := s.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]models.Ticket, 0)
	for rows.Next() {
		var t models.Ticket
		if err := rows.Scan(&t.ID, &t.UserID, &t.Subject, &t.Status, &t.CreatedAt, &t.UpdatedAt,
			&t.MessageCount); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// GetTicket loads a ticket with its messages. If userID is non-empty, the
// ticket must belong to that user (ownership check for the user-facing route).
func (s *Store) GetTicket(ctx context.Context, ticketID, userID string) (models.Ticket, error) {
	var t models.Ticket
	sql := `SELECT ` + ticketCols + ` FROM tickets WHERE id = $1`
	args := []any{ticketID}
	if userID != "" {
		sql += ` AND user_id = $2`
		args = append(args, userID)
	}
	err := s.pool.QueryRow(ctx, sql, args...).
		Scan(&t.ID, &t.UserID, &t.Subject, &t.Status, &t.CreatedAt, &t.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Ticket{}, ErrNotFound
	}
	if err != nil {
		return models.Ticket{}, err
	}

	rows, err := s.pool.Query(ctx,
		`SELECT id, ticket_id, author_user_id, body, is_staff, created_at
		   FROM ticket_messages WHERE ticket_id = $1 ORDER BY created_at`, ticketID)
	if err != nil {
		return models.Ticket{}, err
	}
	defer rows.Close()
	t.Messages = make([]models.TicketMessage, 0)
	for rows.Next() {
		var m models.TicketMessage
		if err := rows.Scan(&m.ID, &m.TicketID, &m.AuthorUserID, &m.Body, &m.IsStaff, &m.CreatedAt); err != nil {
			return models.Ticket{}, err
		}
		t.Messages = append(t.Messages, m)
	}
	return t, rows.Err()
}

// AddTicketMessage appends a reply. isStaff marks an admin/staff reply. The
// caller must have verified ownership/authorization. Touches updated_at.
func (s *Store) AddTicketMessage(ctx context.Context, ticketID, authorID, body string, isStaff bool) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	ct, err := tx.Exec(ctx,
		`INSERT INTO ticket_messages (ticket_id, author_user_id, body, is_staff)
		 SELECT $1, $2, $3, $4 WHERE EXISTS (SELECT 1 FROM tickets WHERE id = $1)`,
		ticketID, authorID, body, isStaff)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	if _, err := tx.Exec(ctx, `UPDATE tickets SET updated_at = now() WHERE id = $1`, ticketID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// UpdateTicketStatus sets a ticket's status (admin).
func (s *Store) UpdateTicketStatus(ctx context.Context, ticketID, status string) error {
	return s.execOwned(ctx, `UPDATE tickets SET status = $2 WHERE id = $1`, ticketID, status)
}
