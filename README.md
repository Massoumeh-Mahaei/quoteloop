# QuoteLoop

QuoteLoop helps small service businesses turn more estimates into booked work.

The first release is a single-user workspace for tracking clients, jobs, quotes,
and the follow-ups that need attention.

## Product scope: version 1

- Create and view clients
- Record a job for a client
- Create quote revisions while keeping quote history
- Track a quote through Draft, Sent, Won, Lost, or Expired
- Schedule and complete follow-ups
- See due follow-ups and open quote value on a dashboard

Not included in version 1: authentication, team accounts, email/SMS delivery,
payments, accounting integrations, or AI features.

## Planned stack

- Frontend: React + TypeScript (Vite)
- Backend: Go 1.22+ REST API with Clean Architecture
- Database: PostgreSQL
- Local development: Docker Compose

## Repository layout

```text
backend/     Go API
frontend/    React + TypeScript application
docs/        Product and technical decisions

```

## Running locally

1. Install Go and start Docker Desktop.
2. From the repository root, run `cp .env.example .env`. Check that the username, password, and database name in `DATABASE_URL` match `POSTGRES_USER`, `POSTGRES_PASSWORD`, and `POSTGRES_DB` in `.env`.
3. Start PostgreSQL with `docker compose up -d postgres`. Once PostgreSQL is healthy, start the API with `make run`.
4. In a second terminal, run `curl -i http://localhost:8080/health`. Expect `200 OK` with `{"status":"ok"}`.