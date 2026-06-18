package main

import (
	"log"
	"os"

	"task-scheduler/pkg/db"
	"task-scheduler/pkg/server"
)

func main() {
	// Инициализация базы данных
	dbFile := os.Getenv("TODO_DBFILE")
	if dbFile == "" {
		dbFile = "scheduler.db"
	}
	if err := db.Init(dbFile); err != nil {
		log.Fatalf("Ошибка инициализации БД: %v", err)
	}
	defer db.Close()

	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = "7540"
	}

	webDir := "./web"

	if err := server.Start(port, webDir); err != nil {
		log.Printf("Ошибка запуска сервера: %v", err)
		os.Exit(1)
	}
}
