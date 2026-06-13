# WMS

Scaffold for the warehouse management system.

## Frontend

- Next.js 16.2.x
- Bun 1.3.3
- Mantine, React Query, Zustand, and the future orval-generated API layer

## Backend

- Go 1.26.4
- Fiber v2
- In-memory auth and product repositories for the scaffold, with PostgreSQL added to the compose stack for the next persistence step

## Infrastructure

- Traefik fronts the frontend and backend on `http://wms.localhost`
- PostgreSQL runs as the local database service
- OpenTelemetry Collector receives OTLP traffic on ports `4317` and `4318`

## Run

Frontend:

```bash
cd frontend
bun install
bun dev
```

Backend:

```bash
cd backend
go test ./...
go run ./cmd/api
```

Docker Compose:

```bash
docker compose up --build
```
