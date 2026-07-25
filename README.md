# Pantry

Grocery app used to generate grocery lists based on meals you save.

This repo is a monorepo with three main pieces:

- `apps/web` — React frontend (Vite + TypeScript)
- `apps/api` — Go HTTP API
- `database/` — MySQL schema and seed data (loaded via Docker)

## Prerequisites

- [Docker Desktop](https://www.docker.com/products/docker-desktop/) (for MySQL)
- [Go 1.22+](https://go.dev/dl/)
- [Node.js 20+](https://nodejs.org/) (for the frontend)

## Getting started

### 1. Configure environment

```bash
cp .env.example .env
```

Edit `.env` if you want to change database credentials or the API port. Docker Compose and the Go API both read from this file.

### 2. Start MySQL

```bash
docker compose up -d
```

MySQL listens on `localhost:${MYSQL_PORT}` (default `3306`) using the credentials from `.env`.

### 3. Start the API

```bash
cd apps/api
go run ./cmd/server
```

The API runs at [http://localhost:8080](http://localhost:8080).

Endpoints:

- `GET /health` — health check
- `GET /api/meals` — list saved meals
- `POST /api/meals` — create a meal (`{ "name": "Taco night" }`)

### 4. Start the frontend

```bash
cd apps/web
cp .env.example .env.local
npm install
npm run dev
```

The app runs at [http://localhost:5173](http://localhost:5173).

## Project layout

```
pantry/
├── apps/
│   ├── api/          # Go backend
│   └── web/          # React frontend
├── database/
│   └── init/         # SQL run on first MySQL startup
└── docker-compose.yml
```

## Development notes

- Copy `.env.example` to `.env` at the repo root for local database and API settings.
- The API loads `.env` from the repo root (or `apps/api/.env` for local overrides).
- You can set `DATABASE_DSN` directly, or use `MYSQL_USER`, `MYSQL_PASSWORD`, `MYSQL_DATABASE`, `MYSQL_HOST`, and `MYSQL_PORT`.
- The frontend reads `VITE_API_URL` (defaults to `http://localhost:8080`).
- CORS is enabled on the API for local frontend development.
