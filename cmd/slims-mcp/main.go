package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/rs/zerolog"

	"github.com/prisma-ddti/slims-mcp/internal/config"
	"github.com/prisma-ddti/slims-mcp/internal/db"
	"github.com/prisma-ddti/slims-mcp/internal/tools"
)

const correlationID = "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11"

func main() {
	_ = godotenv.Load()

	cfg, err := config.New()
	if err != nil {
		os.Exit(1)
	}

	logger := zerolog.New(os.Stderr).With().Timestamp().Logger().Level(cfg.LogLevel)

	logger.Info().Str("id", correlationID).Msg("starting slims-mcp server")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		logger.Info().Str("id", correlationID).Msg("shutting down")
		cancel()
	}()

	database, err := db.New(ctx, cfg, logger)
	if err != nil {
		logger.Error().Str("id", correlationID).Err(err).Msg("failed to connect to database")
		os.Exit(1)
	}
	defer database.Close()

	s := server.NewMCPServer(
		"slims-mcp",
		"1.0.0",
		server.WithToolCapabilities(true),
	)

	registerTools(s, database, logger)

	logger.Info().Str("id", correlationID).Msg("mcp server ready, serving via stdio")

	if err := server.ServeStdio(s); err != nil {
		logger.Error().Str("id", correlationID).Err(err).Msg("server error")
		os.Exit(1)
	}
}

func registerTools(s *server.MCPServer, database *db.DB, logger zerolog.Logger) {
	s.AddTool(
		mcp.NewTool("search_books",
			mcp.WithDescription("Mencari buku berdasarkan judul, pengarang, atau subjek dengan dukungan paginasi"),
			mcp.WithString("query",
				mcp.Required(),
				mcp.Description("Kata kunci pencarian (cocok dengan judul, pengarang, atau subjek)"),
			),
			mcp.WithString("year",
				mcp.Description("Filter berdasarkan tahun terbit"),
			),
			mcp.WithNumber("page",
				mcp.Description("Nomor halaman (default: 1)"),
			),
			mcp.WithNumber("limit",
				mcp.Description("Jumlah hasil per halaman (default: 10, maks: 50)"),
			),
		),
		tools.SearchBooksHandler(database, logger),
	)

	s.AddTool(
		mcp.NewTool("search_latest_books",
			mcp.WithDescription("Mendapatkan daftar buku terbaru"),
			mcp.WithNumber("limit",
				mcp.Description("Jumlah buku yang ditampilkan (default: 10, maks: 50)"),
			),
		),
		tools.LatestBooksHandler(database, logger),
	)

	s.AddTool(
		mcp.NewTool("search_popular_books",
			mcp.WithDescription("Mendapatkan daftar buku paling populer berdasarkan riwayat peminjaman"),
			mcp.WithNumber("limit",
				mcp.Description("Jumlah buku yang ditampilkan (default: 10, maks: 50)"),
			),
		),
		tools.PopularBooksHandler(database, logger),
	)

	s.AddTool(
		mcp.NewTool("check_book_availability",
			mcp.WithDescription("Memeriksa status ketersediaan buku berdasarkan ID bibliografi"),
			mcp.WithNumber("biblio_id",
				mcp.Required(),
				mcp.Description("ID bibliografi buku yang akan diperiksa"),
			),
		),
		tools.AvailabilityHandler(database, logger),
	)

	s.AddTool(
		mcp.NewTool("get_total_books",
			mcp.WithDescription("Mendapatkan jumlah total buku dan eksemplar"),
		),
		tools.StatsHandler(database, logger),
	)

	s.AddTool(
		mcp.NewTool("get_popular_subjects",
			mcp.WithDescription("Mendapatkan daftar subjek/topik paling populer"),
			mcp.WithNumber("limit",
				mcp.Description("Jumlah subjek yang ditampilkan (default: 10, maks: 50)"),
			),
		),
		tools.SubjectsHandler(database, logger),
	)
}
