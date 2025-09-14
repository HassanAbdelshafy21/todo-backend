package main

import (
	"log"

	"github.com/yourname/todo-backend/internal/config"
	httpHandler "github.com/yourname/todo-backend/internal/http"
	"github.com/yourname/todo-backend/internal/server"
	"github.com/yourname/todo-backend/internal/storage"
	"github.com/yourname/todo-backend/internal/todo"
)

func main() {
	cfg := config.Load()

	repo := storage.NewMemoryRepository()
	service := todo.NewService(repo)
	handler := httpHandler.NewHandler(service)
	srv := server.NewServer(handler, cfg.Port)

	if err := srv.Start(); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}