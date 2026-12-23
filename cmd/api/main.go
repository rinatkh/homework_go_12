package main

import (
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/rinatkh/homework_backend_3/internal/httpapi"
	"github.com/rinatkh/homework_backend_3/internal/httpapi/handler"
	"github.com/rinatkh/homework_backend_3/internal/repository/memory"
	"github.com/rinatkh/homework_backend_3/internal/usecase"
)

// Компилятор проверяет обе границы. Только здесь собраны конкретные типы.
var _ handler.NoteUseCase = (*usecase.UseCase)(nil)
var _ usecase.Repository = (*memory.NoteRepository)(nil)

func main() {
	// Один экземпляр на весь срок работы сервера, как Store в ДЗ 11.
	// TODO(09): оберни router в middleware, которое пишет метод, путь и длительность.
	repository := memory.NewNoteRepository()
	useCase := usecase.New(repository)
	noteHandler := handler.NewNoteHandler(useCase)
	router := httpapi.NewRouter(noteHandler)

	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	server := &http.Server{
		Addr:              addr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}
	slog.Info("Запуск Notes API", "addr", server.Addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		slog.Error("Ошибка запуска сервера", "error", err)
		os.Exit(1)
	}
}
