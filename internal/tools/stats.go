package tools

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/rs/zerolog"

	"github.com/prisma-ddti/slims-mcp/internal/db"
)

func StatsHandler(database *db.DB, logger zerolog.Logger) func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		logger.Info().Str("id", correlationID).Msg("fetching total books count")

		var totalBooks int
		err := database.QueryRowContext(ctx,
			"SELECT COUNT(*) FROM biblio WHERE opac_hide = 0",
		).Scan(&totalBooks)
		if err != nil {
			logger.Error().Str("id", correlationID).Err(err).Msg("count query failed")
			return mcp.NewToolResultError(fmt.Sprintf("database error: %v", err)), nil
		}

		var totalItems int
		err = database.QueryRowContext(ctx,
			"SELECT COUNT(*) FROM item",
		).Scan(&totalItems)
		if err != nil {
			logger.Error().Str("id", correlationID).Err(err).Msg("items count query failed")
			totalItems = 0
		}

		logger.Info().Str("id", correlationID).Int("books", totalBooks).Int("items", totalItems).Msg("stats fetched")

		result := fmt.Sprintf("📚 Statistik Perpustakaan:\n\n- Total Judul: %d\n- Total Eksemplar: %d", totalBooks, totalItems)
		return mcp.NewToolResultText(result), nil
	}
}
