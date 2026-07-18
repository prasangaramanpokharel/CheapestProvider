// Package mail sends transactional email through Resend. A nil *Sender is safe:
// callers treat email as best-effort, so an unconfigured gateway simply skips it.
package mail

import (
	"context"

	"github.com/resend/resend-go/v3"
)

// Sender delivers HTML email via Resend. Construct with New; a zero/nil Sender
// must never be called (guard with the core.Emailer nil check upstream).
type Sender struct {
	client *resend.Client
	from   string
}

// New returns a Resend-backed Sender. from is the verified "From" address, e.g.
// "CheapestModel <noreply@yourdomain.com>".
func New(apiKey, from string) *Sender {
	return &Sender{client: resend.NewClient(apiKey), from: from}
}

// Send delivers one HTML email. Blocking; callers run it off the request path.
func (s *Sender) Send(ctx context.Context, to, subject, html string) error {
	_, err := s.client.Emails.SendWithContext(ctx, &resend.SendEmailRequest{
		From:    s.from,
		To:      []string{to},
		Subject: subject,
		Html:    html,
	})
	return err
}
