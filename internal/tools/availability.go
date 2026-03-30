package tools

import (
	"context"
	"fmt"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/rs/zerolog"

	"github.com/prisma-ddti/slims-mcp/internal/db"
)

type ItemStatus struct {
	ItemCode   string `json:"item_code"`
	Location   string `json:"location"`
	Status     string `json:"status"`
	IsOnLoan   bool   `json:"is_on_loan"`
	DueDate    string `json:"due_date,omitempty"`
	CallNumber string `json:"call_number,omitempty"`
}

type AvailabilityResult struct {
	BiblioID        int64        `json:"biblio_id"`
	Title           string       `json:"title"`
	TotalCopies     int          `json:"total_copies"`
	AvailableCopies int          `json:"available_copies"`
	OnLoanCopies    int          `json:"on_loan_copies"`
	Items           []ItemStatus `json:"items"`
}

func AvailabilityHandler(database *db.DB, logger zerolog.Logger) func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		biblioID, err := req.RequireFloat("biblio_id")
		if err != nil {
			return mcp.NewToolResultError("biblio_id parameter is required"), nil
		}

		biblioIDInt := int64(biblioID)
		logger.Info().Str("id", correlationID).Int64("biblio_id", biblioIDInt).Msg("checking book availability")

		var title string
		err = database.QueryRowContext(ctx,
			"SELECT title FROM biblio WHERE biblio_id = ? AND opac_hide = 0",
			biblioIDInt,
		).Scan(&title)
		if err != nil {
			logger.Error().Str("id", correlationID).Err(err).Msg("book not found")
			return mcp.NewToolResultError(fmt.Sprintf("book with ID %d not found", biblioIDInt)), nil
		}

		query := `
			SELECT
				i.item_code,
				COALESCE(l.location_name, 'Unknown') as location,
				COALESCE(s.item_status_name, 'Available') as status,
				i.call_number,
				CASE WHEN loan.item_code IS NOT NULL AND loan.is_return = 0 THEN 1 ELSE 0 END as is_on_loan,
				loan.due_date
			FROM item i
			LEFT JOIN mst_location l ON i.location_id = l.location_id
			LEFT JOIN mst_item_status s ON i.item_status_id = s.item_status_id
			LEFT JOIN loan ON i.item_code = loan.item_code AND loan.is_return = 0
			WHERE i.biblio_id = ?
			ORDER BY i.item_code
		`

		rows, err := database.QueryContext(ctx, query, biblioIDInt)
		if err != nil {
			logger.Error().Str("id", correlationID).Err(err).Msg("availability query failed")
			return mcp.NewToolResultError(fmt.Sprintf("database error: %v", err)), nil
		}
		defer rows.Close()

		items := make([]ItemStatus, 0, 10)
		availableCount := 0
		onLoanCount := 0

		for rows.Next() {
			var item ItemStatus
			var isOnLoan int
			var dueDate, callNumber, location, status *string

			if err := rows.Scan(
				&item.ItemCode,
				&location,
				&status,
				&callNumber,
				&isOnLoan,
				&dueDate,
			); err != nil {
				logger.Error().Str("id", correlationID).Err(err).Msg("failed to scan row")
				continue
			}

			if location != nil {
				item.Location = *location
			}
			if status != nil {
				item.Status = *status
			}
			if callNumber != nil {
				item.CallNumber = *callNumber
			}
			item.IsOnLoan = isOnLoan == 1
			if dueDate != nil {
				item.DueDate = *dueDate
			}

			if item.IsOnLoan {
				onLoanCount++
			} else if item.Status == "Available" || item.Status == "" {
				availableCount++
			}

			items = append(items, item)
		}

		if err := rows.Err(); err != nil {
			logger.Error().Str("id", correlationID).Err(err).Msg("rows iteration error")
			return mcp.NewToolResultError(fmt.Sprintf("database error: %v", err)), nil
		}

		result := AvailabilityResult{
			BiblioID:        biblioIDInt,
			Title:           title,
			TotalCopies:     len(items),
			AvailableCopies: availableCount,
			OnLoanCopies:    onLoanCount,
			Items:           items,
		}

		logger.Info().Str("id", correlationID).
			Int("total", result.TotalCopies).
			Int("available", result.AvailableCopies).
			Msg("availability check completed")

		var sb strings.Builder
		fmt.Fprintf(&sb, "**%s** (ID: %d)\n\n", result.Title, result.BiblioID)
		fmt.Fprintf(&sb, "📚 Total Eksemplar: %d\n", result.TotalCopies)
		fmt.Fprintf(&sb, "✅ Tersedia: %d\n", result.AvailableCopies)
		fmt.Fprintf(&sb, "📖 Dipinjam: %d\n\n", result.OnLoanCopies)

		if len(result.Items) > 0 {
			sb.WriteString("**Detail Eksemplar:**\n")
			for _, item := range result.Items {
				status := "✅ Tersedia"
				if item.IsOnLoan {
					status = fmt.Sprintf("📖 Dipinjam (jatuh tempo: %s)", item.DueDate)
				} else if item.Status != "Available" && item.Status != "" {
					status = fmt.Sprintf("⚠️ %s", item.Status)
				}
				fmt.Fprintf(&sb, "- %s @ %s: %s\n", item.ItemCode, item.Location, status)
			}
		} else {
			sb.WriteString("Tidak ada eksemplar terdaftar untuk buku ini.\n")
		}

		return mcp.NewToolResultText(sb.String()), nil
	}
}
