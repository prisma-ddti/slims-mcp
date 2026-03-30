# slims-mcp

An MCP (Model Context Protocol) server that connects to SLIMS (Senayan Library Management System) database to provide library search and information capabilities.

> **Note:** Currently tested with SLIMS version 9 (Bulian). Other versions may require adjustments.

## Features

- **search_books** - Search books by title, author, or subject with pagination
- **search_latest_books** - Get recently added books
- **search_popular_books** - Get most borrowed books based on loan history
- **check_book_availability** - Check if a book is available for borrowing
- **get_total_books** - Get total book count statistics
- **get_popular_subjects** - Get popular subjects/topics

## Installation

```bash
go build -o slims-mcp ./cmd/slims-mcp
```

## Configuration

Set environment variables before running:

| Variable          | Required | Default     | Description                          |
| ----------------- | -------- | ----------- | ------------------------------------ |
| `SLIMS_DB_HOST`   | No       | `localhost` | MySQL host                           |
| `SLIMS_DB_PORT`   | No       | `3306`      | MySQL port                           |
| `SLIMS_DB_USER`   | **Yes**  | -           | MySQL username                       |
| `SLIMS_DB_PASS`   | **Yes**  | -           | MySQL password                       |
| `SLIMS_DB_NAME`   | No       | `slims`     | Database name                        |
| `SLIMS_LOG_LEVEL` | No       | `info`      | Log level (debug, info, warn, error) |

## Usage

### Using .env file (Recommended)

Create a `.env` file in the project directory and use `cwd` in your MCP config:

```json
{
	"mcpServers": {
		"slims": {
			"command": "/path/to/slims-mcp",
			"cwd": "/path/to/slims-mcp"
		}
	}
}
```

### Using inline environment variables

```json
{
	"mcpServers": {
		"slims": {
			"command": "/path/to/slims-mcp",
			"env": {
				"SLIMS_DB_HOST": "localhost",
				"SLIMS_DB_USER": "your_user",
				"SLIMS_DB_PASS": "your_password",
				"SLIMS_DB_NAME": "slims"
			}
		}
	}
}
```

### MCP Client Config Locations

| Client         | Config Path                                   |
| -------------- | --------------------------------------------- |
| Gemini CLI     | `~/.gemini/settings.json`                     |
| Claude Desktop | `~/.config/claude/claude_desktop_config.json` |
| Claude Code    | `~/.claude/settings.json`                     |

## License

MIT
