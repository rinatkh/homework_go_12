package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/rinatkh/homework_backend_3/internal/httpapi"
	"github.com/rinatkh/homework_backend_3/internal/httpapi/handler"
	"github.com/rinatkh/homework_backend_3/internal/note"
	"github.com/rinatkh/homework_backend_3/internal/repository/postgres"
)

func main() {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		slog.Error("DATABASE_URL не задан, см. .env.example")
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		slog.Error("Ошибка настройки PostgreSQL")
		os.Exit(1)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		slog.Error("PostgreSQL недоступен")
		pool.Close()
		os.Exit(1)
	}

	// TODO(09): оберни router в middleware для логирования метода, пути без
	// query и длительности. Не записывай текст заметок и DATABASE_URL.
	repository := postgres.NewNoteRepository(pool)
	useCase := note.NewUseCase(repository)
	noteHandler := handler.NewNoteHandler(useCase)
	router := httpapi.NewRouter(noteHandler)

	server := &http.Server{
		Addr:              ":8080",
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}
	slog.Info("Notes API запущен", "addr", server.Addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		slog.Error("Ошибка запуска сервера", "error", err)
		pool.Close()
		os.Exit(1)
	}
}
