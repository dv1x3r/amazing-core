# AGENTS.md

Guidelines for AI agents working on the Amazing Core repository.

## Project overview

- Amazing Core is an open-source server emulator for **Amazing World** (MMO, shut down 2018)
- Original client: Unity, communicates with server via a custom TCP-based GSF protocol
- Amazing Core reimplements server-side behavior
- Many handlers and gameplay systems are **incomplete or placeholders** and must not be assumed to exist

## Client reference

- `Assembly-CSharp/` (if present) contains C# client code for:
  - Protocol message structures and field types
  - Request/response workflows
  - Verifying server implementation matches client expectations
- Message implementation:
  - Verify request/response types in `Assembly-CSharp/*.cs` first
  - Do not create handlers for unused or unimplemented messages

## Development environment

- Language: **Go 1.25** (pinned, do not modify go.mod or go.sum without permission)
- Database: **SQLite** (migrations via goose)
  - `CGO_ENABLED=0` → `modernc.org/sqlite` (default)
  - `CGO_ENABLED=1` → `github.com/mattn/go-sqlite3`
- Driver-specific logic:
  - `internal/lib/db/sqlite_nocgo.go` — `CGO_ENABLED=0`
  - `internal/lib/db/sqlite_cgo.go` — `CGO_ENABLED=1`

## Build & test

Server binary:

- `make build` — compile binary to `./build/server`
- `make run` — build & run server
- `make test` — run tests (verbose)
- `make generate` — run Go code generators (e.g., `stringer` for enums in `internal/network/gsf/types/`)

Database migrations (`./data_db/core.db`):

- `make db-status` — show migration status
- `make db-up` — apply all migrations
- `make db-up-by-one` — apply next migration
- `make db-down` — rollback last migration
- `make db-reset` — rollback all migrations
- `make db-create` — create new migration (interactive)

## Repository structure

### cmd/

Entry points, primary server: `cmd/server/main.go`

- Initialize the database and apply migrations
- Start HTTP API (default port 3000)
- Start TCP game server (default port 8182)
- Start WebSocket game server for the web client (default port 3001)
- A server without an address in `config.json` does not start
- **Agents**: avoid alternative entry points unless required

### data/

SQL schemas and migrations:

- `data/sql/core_db/base.sql` — `core.db` schema and data
- `data/sql/core_db/updates/` — incremental migrations
- `data/sql/blob_db/base.sql` — `blob.db` schema
- **Append-only** migrations; never modify applied files

### internal/api/

HTTP API & admin dashboard backend:

- API handlers live under `internal/api/routes/`
- API/admin service logic lives in `internal/api/services/`
- `internal/api/services` may use dashboard-facing helpers such as `w2go`
- **Keep API handlers thin**; delegate logic to `internal/api/services`

### internal/game/

TCP game server and game-facing runtime logic:

- Message handlers and routing live directly under `internal/game/`
- `websocket.go` accepts the web client, it shares the handlers, the sessions and the world with TCP
- Game/client service logic lives in `internal/game/services/`
- `internal/game/services` is a single package with one `Service` type
- Multiplayer lives in `internal/game/worldsync/`: who is where and what the other players see
- Game services may use the `w2db` helpers (`SelectContext`, `InsertContext`, `UpdateContext`) where they are simpler than plain SQL
- Keep game handlers focused on protocol workflow; delegate database and DTO assembly to `internal/game/services`

### internal/network/

TCP game server protocol handling:

- Key subfolders and files:
  - `gsf/` — networking protocol implementation
    - `server.go` — message loop of a connection, `tcpserver` and `webserver` accept the connections
    - `router.go` — message routing
    - `protocol.go` — protocol interface and slice/map helpers
    - `types/` — DTO types and enums, used within messages
    - `messages/` — DTO message types that implement client-server interaction, may reference `types/`
    - `notify/` — DTO types of the messages without a response, e.g. movement and chat
    - `bitprotocol/` — bit-level protocol encoding and decoding, the original client over TCP
    - `jsonprotocol/` — the same messages in JSON, the web client over a WebSocket
- Use `ReadSlice`/`WriteSlice`, `ReadMap`/`WriteMap`, `ReadObject`/`WriteObject` helpers
- **Do not break wire compatibility**
- **Do not modify existing message structures** unless verified in client code or explicitly instructed.

### internal/config/

Centralized config from `config.json` (ports, DB paths, logger)

### internal/lib/

- Utilities: `db/`, `logger/`, `wrap/` etc.
- `tcpserver/` — accepts TCP connections, used by the game server
- `webserver/` — HTTP server with the common middleware, used by the API and the WebSocket game server
- Reusable across the codebase

### tools/

- Developer utilities; only `cache.py` is embedded into the server, for the metadata of asset files
- **Do not import anything else into production code**

### web/

- Embedded admin dashboard assets
- Plain JavaScript; **no build tools or package managers**

## Engineering guidelines

These rules apply across the entire codebase unless explicitly stated otherwise.

### Agent behavior

Agents may:

- Implement requested features or message handlers
- Fill placeholders only if behavior is confirmed by client code or instructions
- Refactor locally for clarity without changing behavior

Agents must NOT:

- Invent gameplay rules, formulas, progression, or economy logic
- Guess protocol semantics or message usage
- Run any build/test commands without explicit permission or instruction

For any non-trivial change:

- State necessity
- Cite references (client code, pattern, instruction)
- List assumptions

If unclear:

- Prefer TODOs/stubs over speculation
- Ask a single, specific clarification

Agents are **implementation assistants**, not designers.

### Code principles

- Prefer **clarity, correctness, minimal scope**
- Follow **existing architecture**; extend rather than duplicate
- Keep **Go idiomatic**, small, and incremental
- When in doubt, do nothing and ask.
