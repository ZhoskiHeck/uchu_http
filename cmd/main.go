package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	// Создаем логгер
	logger := log.New(os.Stdout, "SERVER: ", log.Ldate|log.Ltime|log.Lshortfile)

	// Создаем сервер
	srv := server.New(logger)

	// Запускаем сервер
	logger.Printf("Starting server on port 8080")
	err := srv.Start()
	if err != nil {
		logger.Fatalf("Server startup failed: %v", err)
	}
}
