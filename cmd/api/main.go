package main

import (
	"context"
	"log"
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
		log.Fatal("DATABASE_URL не задан; см. .env.example")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		log.Fatal(err)
	}

	// TODO(09): проверь направление сборки зависимостей:
	// PostgreSQL Repository → UseCase → Handler → Router.
	repository := postgres.NewNoteRepository(pool)
	useCase := note.NewUseCase(repository)
	noteHandler := handler.NewNoteHandler(useCase)
	router := httpapi.NewRouter(noteHandler)

	server := &http.Server{
		Addr:              ":8080",
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Println("Notes API запущен на http://localhost:8080")
	log.Fatal(server.ListenAndServe())
}
