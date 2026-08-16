package main

import (
	"log"

	"reading-notes-api/internal/config"
	"reading-notes-api/internal/handler"
	"reading-notes-api/internal/repository"
	"reading-notes-api/internal/router"
	"reading-notes-api/internal/service"
)

func main() {
	cfg := config.Load()

	db, err := repository.Open(cfg.DBPath)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer db.Close()

	if err := repository.ApplyMigrations(db); err != nil {
		log.Fatalf("apply migrations: %v", err)
	}

	bookRepo := repository.NewBookRepository(db)
	noteRepo := repository.NewNoteRepository(db)
	bookService := service.NewBookService(bookRepo)
	noteService := service.NewNoteService(noteRepo, bookRepo)
	bookHandler := handler.NewBookHandler(bookService)
	noteHandler := handler.NewNoteHandler(noteService)

	engine := router.New(bookHandler, noteHandler)
	log.Printf("reading-notes-api listening on %s", cfg.HTTPAddr)
	if err := engine.Run(cfg.HTTPAddr); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}
