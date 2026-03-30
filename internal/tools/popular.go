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

type PopularBook struct {
	BookResult
	LoanCount int `json:"loan_count"`
}

func PopularBooksHandler(database *db.DB, logger zerolog.Logger) func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		limit := int(req.GetFloat("limit", 10))

		if limit < 1 {
			limit = 10
		}
		if limit > 50 {
			limit = 50
		}

		logger.Info().Str("id", correlationID).Int("limit", limit).Msg("fetching popular books")

		query := `
			SELECT b.biblio_id, b.title,
				   GROUP_CONCAT(DISTINCT a.author_name SEPARATOR ', ') as authors,
				   p.publisher_name, b.publish_year, b.isbn_issn, b.call_number, b.image,
				   lh_top.loan_count
			FROM (
				SELECT lh.biblio_id, COUNT(lh.loan_id) as loan_count
				FROM loan_history lh
				INNER JOIN biblio b ON lh.biblio_id = b.biblio_id
				WHERE b.opac_hide = 0
				GROUP BY lh.biblio_id
				ORDER BY loan_count DESC
				LIMIT ?
			) lh_top
			INNER JOIN biblio b ON lh_top.biblio_id = b.biblio_id
			LEFT JOIN biblio_author ba ON b.biblio_id = ba.biblio_id
			LEFT JOIN mst_author a ON ba.author_id = a.author_id
			LEFT JOIN mst_publisher p ON b.publisher_id = p.publisher_id
			GROUP BY b.biblio_id
			ORDER BY lh_top.loan_count DESC
		`

		rows, err := database.QueryContext(ctx, query, limit)
		if err != nil {
			logger.Error().Str("id", correlationID).Err(err).Msg("popular books query failed")
			return mcp.NewToolResultError(fmt.Sprintf("database error: %v", err)), nil
		}
		defer rows.Close()

		results := make([]PopularBook, 0, limit)

		for rows.Next() {
			var book PopularBook
			var author, publisher, year, isbn, callNumber, image sql.NullString

			if err := rows.Scan(
				&book.BiblioID,
				&book.Title,
				&author,
				&publisher,
				&year,
				&isbn,
				&callNumber,
				&image,
				&book.LoanCount,
			); err != nil {
				logger.Error().Str("id", correlationID).Err(err).Msg("failed to scan row")
				continue
			}

			book.Author = author.String
			book.Publisher = publisher.String
			book.PublishYear = year.String
			book.ISBN = isbn.String
			book.CallNumber = callNumber.String
			book.Image = image.String

			results = append(results, book)
		}

		if err := rows.Err(); err != nil {
			logger.Error().Str("id", correlationID).Err(err).Msg("rows iteration error")
			return mcp.NewToolResultError(fmt.Sprintf("database error: %v", err)), nil
		}

		logger.Info().Str("id", correlationID).Int("count", len(results)).Msg("popular books fetched")

		if len(results) == 0 {
			return mcp.NewToolResultText("Tidak ada riwayat peminjaman. Perpustakaan mungkin baru atau belum ada data sirkulasi."), nil
		}

		var sb strings.Builder
		fmt.Fprintf(&sb, "Top %d buku paling populer:\n\n", len(results))

		for i, book := range results {
			fmt.Fprintf(&sb, "%d. **%s** (%d peminjaman)\n", i+1, book.Title, book.LoanCount)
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
			sb.WriteString("\n")
		}

		return mcp.NewToolResultText(sb.String()), nil
	}
}
