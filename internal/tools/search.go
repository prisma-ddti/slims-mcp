package tools

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/rs/zerolog"

	"github.com/prisma-ddti/slims-mcp/internal/db"
)

const correlationID = "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11"

type BookResult struct {
	BiblioID    int64  `json:"biblio_id"`
	Title       string `json:"title"`
	Author      string `json:"author,omitempty"`
	Publisher   string `json:"publisher,omitempty"`
	PublishYear string `json:"publish_year,omitempty"`
	ISBN        string `json:"isbn,omitempty"`
	CallNumber  string `json:"call_number,omitempty"`
	Topic       string `json:"topic,omitempty"`
	Image       string `json:"image,omitempty"`
}

func SearchBooksHandler(database *db.DB, logger zerolog.Logger) func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		query, err := req.RequireString("query")
		if err != nil {
			return mcp.NewToolResultError("query parameter is required"), nil
		}

		year := req.GetString("year", "")
		page := int(req.GetFloat("page", 1))
		limit := int(req.GetFloat("limit", 10))

		if page < 1 {
			page = 1
		}
		if limit < 1 {
			limit = 10
		}
		if limit > 50 {
			limit = 50
		}

		offset := (page - 1) * limit

		logger.Info().Str("id", correlationID).
			Str("query", query).
			Str("year", year).
			Int("page", page).
			Int("limit", limit).
			Msg("searching books")

		var sqlQuery strings.Builder
		args := make([]any, 0, 6)

		searchPattern := "%" + query + "%"

		sqlQuery.WriteString(`
			SELECT biblio_id, title, author, publisher, publish_year, isbn_issn, call_number, topic, image
			FROM search_biblio
			WHERE opac_hide = 0
			AND (title LIKE ? OR author LIKE ? OR topic LIKE ?)
		`)
		args = append(args, searchPattern, searchPattern, searchPattern)

		if year != "" {
			sqlQuery.WriteString(" AND publish_year = ?")
			args = append(args, year)
		}

		sqlQuery.WriteString(" ORDER BY title ASC")
		sqlQuery.WriteString(" LIMIT ? OFFSET ?")
		args = append(args, limit, offset)

		rows, err := database.QueryContext(ctx, sqlQuery.String(), args...)
		if err != nil {
			logger.Error().Str("id", correlationID).Err(err).Msg("search query failed")
			return mcp.NewToolResultError(fmt.Sprintf("database error: %v", err)), nil
		}
		defer rows.Close()

		results := make([]BookResult, 0, limit)

		for rows.Next() {
			var book BookResult
			var author, publisher, year, isbn, callNumber, topic, image sql.NullString

			if err := rows.Scan(
				&book.BiblioID,
				&book.Title,
				&author,
				&publisher,
				&year,
				&isbn,
				&callNumber,
				&topic,
				&image,
			); err != nil {
				logger.Error().Str("id", correlationID).Err(err).Msg("failed to scan row")
				continue
			}

			book.Author = author.String
			book.Publisher = publisher.String
			book.PublishYear = year.String
			book.ISBN = isbn.String
			book.CallNumber = callNumber.String
			book.Topic = topic.String
			book.Image = image.String

			results = append(results, book)
		}

		if err := rows.Err(); err != nil {
			logger.Error().Str("id", correlationID).Err(err).Msg("rows iteration error")
			return mcp.NewToolResultError(fmt.Sprintf("database error: %v", err)), nil
		}

		logger.Info().Str("id", correlationID).Int("count", len(results)).Msg("search completed")

		if len(results) == 0 {
			return mcp.NewToolResultText("Tidak ditemukan buku yang sesuai dengan kriteria pencarian."), nil
		}

		var sb strings.Builder
		fmt.Fprintf(&sb, "Ditemukan %d buku (halaman %d):\n\n", len(results), page)

		for i, book := range results {
			fmt.Fprintf(&sb, "%d. **%s**\n", i+1, book.Title)
			fmt.Fprintf(&sb, "   - ID: %d\n", book.BiblioID)
			if book.Author != "" {
				fmt.Fprintf(&sb, "   - Pengarang: %s\n", book.Author)
			}
			if book.Publisher != "" {
				fmt.Fprintf(&sb, "   - Penerbit: %s\n", book.Publisher)
			}
			if book.PublishYear != "" {
				fmt.Fprintf(&sb, "   - Tahun: %s\n", book.PublishYear)
			}
			if book.ISBN != "" {
				fmt.Fprintf(&sb, "   - ISBN: %s\n", book.ISBN)
			}
			if book.CallNumber != "" {
				fmt.Fprintf(&sb, "   - Nomor Panggil: %s\n", book.CallNumber)
			}
			sb.WriteString("\n")
		}

		return mcp.NewToolResultText(sb.String()), nil
	}
}
