package tools

import (
	"context"
	"fmt"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/rs/zerolog"

	"github.com/prisma-ddti/slims-mcp/internal/db"
)

type SubjectStats struct {
	TopicID   int    `json:"topic_id"`
	Topic     string `json:"topic"`
	BookCount int    `json:"book_count"`
}

func SubjectsHandler(database *db.DB, logger zerolog.Logger) func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		limit := int(req.GetFloat("limit", 10))

		if limit < 1 {
			limit = 10
		}
		if limit > 50 {
			limit = 50
		}

		logger.Info().Str("id", correlationID).Int("limit", limit).Msg("fetching popular subjects")

		query := `
			SELECT t.topic_id, t.topic, top_topics.book_count
			FROM (
				SELECT bt.topic_id, COUNT(bt.biblio_id) as book_count
				FROM biblio_topic bt
				INNER JOIN biblio b ON bt.biblio_id = b.biblio_id
				WHERE b.opac_hide = 0
				GROUP BY bt.topic_id
				ORDER BY book_count DESC
				LIMIT ?
			) top_topics
			INNER JOIN mst_topic t ON top_topics.topic_id = t.topic_id
			ORDER BY top_topics.book_count DESC
		`

		rows, err := database.QueryContext(ctx, query, limit)
		if err != nil {
			logger.Error().Str("id", correlationID).Err(err).Msg("subjects query failed")
			return mcp.NewToolResultError(fmt.Sprintf("database error: %v", err)), nil
		}
		defer rows.Close()

		results := make([]SubjectStats, 0, limit)

		for rows.Next() {
			var subject SubjectStats
			if err := rows.Scan(&subject.TopicID, &subject.Topic, &subject.BookCount); err != nil {
				logger.Error().Str("id", correlationID).Err(err).Msg("failed to scan row")
				continue
			}
			results = append(results, subject)
		}

		if err := rows.Err(); err != nil {
			logger.Error().Str("id", correlationID).Err(err).Msg("rows iteration error")
			return mcp.NewToolResultError(fmt.Sprintf("database error: %v", err)), nil
		}

		logger.Info().Str("id", correlationID).Int("count", len(results)).Msg("subjects fetched")

		if len(results) == 0 {
			return mcp.NewToolResultText("Tidak ada subjek yang ditemukan di perpustakaan."), nil
		}

		var sb strings.Builder
		fmt.Fprintf(&sb, "Top %d Subjek Populer:\n\n", len(results))

		for i, subject := range results {
			fmt.Fprintf(&sb, "%d. **%s** (%d buku)\n", i+1, subject.Topic, subject.BookCount)
		}

		return mcp.NewToolResultText(sb.String()), nil
	}
}
