# Security

## Principles

- **Secure by default** — deny unless explicitly allowed.
- API keys are hashed at rest; never logged in plaintext.
- All provider credentials are loaded from the environment / secret store,
  never committed to the repository.
- Requests are authenticated at the middleware layer before reaching any
  provider logic.
- Audit logging captures sensitive actions.

## Reporting a Vulnerability

Please report security issues privately to the maintainers rather than opening
a public issue. Provide steps to reproduce and impact assessment.

## Handling Secrets

- Copy `.env.example` to `.env` for local development; `.env` is git-ignored.
- Rotate provider keys regularly.
- Use least-privilege credentials for datastores and object storage.
