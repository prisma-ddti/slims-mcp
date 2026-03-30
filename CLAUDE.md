# slims-mcp

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Purpose

MCP (Model Context Protocol) server that connects LLMs to a SLiMS (Senayan Library Management System) v9 Bulian MySQL database via stdio transport. Enables LLMs to answer questions about library collections directly from the database.

## Architecture

**Entry point:** `cmd/slims-mcp/main.go` — loads config, opens DB pool, registers 6 MCP tools, serves via stdio, handles graceful shutdown (SIGINT/SIGTERM).

| Package           | Responsibility                                                                                            |
| ----------------- | --------------------------------------------------------------------------------------------------------- |
| `internal/config` | Reads `SLIMS_DB_*` and `SLIMS_LOG_LEVEL` env vars; defaults: localhost:3306, db "slims", log level "info" |
| `internal/db`     | MySQL connection pool (10 max open, 5 idle, 5-min lifetime); logs query timing at debug level             |
| `internal/tools`  | One file per MCP tool; each exports a registration function called from main                              |

**MCP Tools**

| Tool                      | Purpose                                                                      |
| ------------------------- | ---------------------------------------------------------------------------- |
| `search_books`            | LIKE search on `search_biblio` (title/author/topic), pagination, year filter |
| `search_latest_books`     | Recently added books via `input_date DESC` subquery                          |
| `search_popular_books`    | Most borrowed books from `loan_history` counts                               |
| `check_book_availability` | Item copies, loan status, due dates for a biblio_id                          |
| `get_total_books`         | COUNT of titles and physical copies                                          |
| `get_popular_subjects`    | Topics ranked by book count                                                  |

**Key design decisions:**

- Direct MySQL access — SLiMS PHP monolith has no useful API
- LIKE over FULLTEXT — many SLiMS instances lack proper index maintenance
- Subquery optimizations to avoid sorting wide text columns
- User-facing output in Indonesian; internal logs in English
- Structured JSON logging to stderr via zerolog

## Build & Run

```bash
# Build
go build -o slims-mcp ./cmd/slims-mcp

# Run
./slims-mcp

# Run with inline env
SLIMS_DB_USER=root SLIMS_DB_PASS=secret ./slims-mcp
```

There are no tests, linter configs, or build scripts. Verify changes with `go build ./...`.

**Dependencies:** `go-sql-driver/mysql`, `mark3labs/mcp-go`, `rs/zerolog`.
