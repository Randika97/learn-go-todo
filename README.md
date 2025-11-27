# Simple CRUD (Todos) — Go example

This repository contains a small REST API written in Go that demonstrates a CRUD (Create, Read, Update, Delete) service for Todo items. It includes:

- An in-memory store (used for tests and as a fallback).
- A SQLite-backed store with a small migration runner (migrations in `migrations/`).
- A minimal HTTP handler layer that supports listing, searching and paginating todos.
- A multi-stage `Dockerfile` to build a CGO-enabled binary (required by the sqlite driver) and run it in a small runtime image.
- Unit tests covering core behavior and added pagination/search tests.

Purpose
-------

This repo is intended as a learning/demo project showing how to:

- Organize a small Go HTTP service
- Add persistence using SQLite and simple migrations
- Containerize the application with a multi-stage Dockerfile (CGO-enabled build)
- Provide deterministic list/pagination behavior and basic search

Quick start (dev)
-----------------

Prerequisites: Go 1.20+, Docker (optional for container run).

Run tests and start locally:

```powershell
cd 'C:\Development\Team-Arctic\AI-Journey\Learn-Go-Lang\Source-codes\sample-crud-by-copilot'
go test ./...
go run .
```

The server listens on :8080 by default.

Docker (build & run)
--------------------

Build the image (multi-stage, CGO enabled for sqlite driver):

```powershell
docker build -t simple-crud:latest .
```

Run the container and persist the SQLite database to a host folder (example uses `C:\dev\sample-crud-data`):

```powershell
if(-not (Test-Path 'C:\dev\sample-crud-data')) { New-Item -ItemType Directory -Path 'C:\dev\sample-crud-data' | Out-Null }
docker run -d -p 8080:8080 -v 'C:\dev\sample-crud-data:/data' --name simple-crud-local --rm simple-crud:latest
```

Notes:
- The container uses the environment variable `DB_PATH` (default `/data/todos.db`). Mount a host dir to `/data` to persist the DB.
- Migrations under `migrations/` are executed at startup in filename-sorted order.

Database migrations
-------------------

The `migrations/` directory contains SQL files that are executed on startup (sorted by filename). The initial migration creates the `todos` table.

If you prefer a more robust migration system for production, consider `golang-migrate` or `pressly/goose` and track applied migrations in a schema_migrations table.

API — Endpoints & examples
--------------------------

Base URL (default): http://localhost:8080

1) Create a todo
- Method: POST
- Path: `/todos`
- Body (JSON):

	- Required: `title` (string)
	- Optional: `completed` (boolean)

Example request body:

```json
{"title":"buy milk","completed":false}
```

Success response:
- Status: 201 Created
- Body: created todo object (with `id`)

Curl example:

```bash
curl -X POST http://localhost:8080/todos \
	-H "Content-Type: application/json" \
	-d '{"title":"buy milk"}'
```

PowerShell example:

```powershell
$body = @{ title = 'buy milk' } | ConvertTo-Json
Invoke-RestMethod -Method Post -Uri http://localhost:8080/todos -Body $body -ContentType 'application/json'
```

2) Get a todo
- Method: GET
- Path: `/todos/{id}` (replace `{id}` with numeric id)

Success response:
- Status: 200 OK
- Body: todo object

Curl example:

```bash
curl http://localhost:8080/todos/1
```

3) List todos (with search & pagination)
- Method: GET
- Path: `/todos`
- Query params (optional):
	- `q` (string): case-insensitive substring search on title
	- `limit` (int): page size; 0 or omitted = all results
	- `offset` (int): 0-based index

Example:

```bash
curl "http://localhost:8080/todos?q=milk&limit=10&offset=0"
```

4) Update a todo
- Method: PUT
- Path: `/todos/{id}`
- Body: JSON like `{ "title": "...", "completed": true }`

5) Delete a todo
- Method: DELETE
- Path: `/todos/{id}`

Behavior and notes
------------------

- The handlers are backed by a `TodoStore` interface. The repo provides an in-memory implementation (used for tests and fallback) and a SQLite implementation (`store_sqlite.go`).
- The SQLite store switches the `completed` field between integer (DB) and boolean (JSON).
- Migrations are applied at startup by executing each `.sql` file in `migrations/` in filename order. Files should be prefixed numerically (`0001_...`, `0002_...`).

Development notes
-----------------

- The SQLite driver used is `github.com/mattn/go-sqlite3` (CGO required). The Dockerfile enables CGO during build so the produced binary runs on the slim Debian runtime image.
- Tests were added/updated (`handlers_test.go`) to cover pagination and search.

Contributing
------------

PRs are welcome. For larger changes, open an issue first to discuss the approach.

License
-------

This example code is provided as-is for learning. Add a license file if you intend to publish this for reuse.


Docker
------

A Dockerfile is provided. The image builds the Go binary with CGO enabled (required by the sqlite driver) and copies the `migrations/` directory into the image.

To build and run the container locally (PowerShell):

```powershell
docker build -t simple-crud:latest .
# Persist the sqlite DB to a host folder (adjust path as needed)
docker run -p 8080:8080 -v C:\path\to\data:/data --rm simple-crud:latest
```

The container expects the DB path at `/data/todos.db` by default (Env: DB_PATH). Mount a host directory at `/data` to persist the SQLite database between runs.

Persistence and migrations
--------------------------

On startup the server will attempt to open the SQLite DB specified by the `DB_PATH` env var (default `todos.db`) and apply any SQL files found in the `migrations/` directory, in filename-sorted order. If the DB cannot be opened, the server falls back to an in-memory store.

Tests
-----

Unit tests were expanded to cover pagination and simple search. Run:

```powershell
go test ./...
```

