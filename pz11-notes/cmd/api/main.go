package main

import (
	"log"
	"net/http"

	"example.com/notes-api/internal/http"
	"example.com/notes-api/internal/http/handlers"
	"example.com/notes-api/internal/core/service"
	"example.com/notes-api/internal/repo"
)

func main() {
	repo := repo.NewNoteRepoMem()
	svc := service.NewNoteService(repo)
	h := &handlers.Handler{Svc: svc}
	r := http.NewRouter(h)

	log.Println("Server started at :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}