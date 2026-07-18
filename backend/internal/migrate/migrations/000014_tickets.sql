-- +goose Up
-- 000014_tickets (up)
-- Support tickets: a ticket has a subject + status; messages/replies live in a
-- child table. is_staff marks admin replies. 3NF, minimal.

CREATE TABLE tickets (
    id         uuid PRIMARY KEY DEFAULT uuidv7(),
    user_id    uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    subject    text NOT NULL,
    status     text NOT NULL DEFAULT 'open'
                   CHECK (status IN ('open', 'pending', 'resolved', 'closed')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_tickets_user ON tickets(user_id, created_at DESC);

CREATE TRIGGER trg_tickets_updated_at
    BEFORE UPDATE ON tickets
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE ticket_messages (
    id             uuid PRIMARY KEY DEFAULT uuidv7(),
    ticket_id      uuid NOT NULL REFERENCES tickets(id) ON DELETE CASCADE,
    author_user_id uuid REFERENCES users(id) ON DELETE SET NULL,
    body           text NOT NULL,
    is_staff       boolean NOT NULL DEFAULT false,
    created_at     timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_ticket_messages_ticket ON ticket_messages(ticket_id, created_at);

-- +goose Down
-- 000014_tickets (down)
DROP TABLE IF EXISTS ticket_messages;
DROP TABLE IF EXISTS tickets;

