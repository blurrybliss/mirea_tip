// Package main Notes API server.
// @title           Notes API
// @version         1.0
// @description     Educational REST API for notes (CRUD).
// @contact.name    Backend Course
// @contact.email   example@university.ru
// @BasePath        /api/v1
package main

import (
	"log"
	"net/http"

	httpSwagger "github.com/swaggo/http-swagger"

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

	r.Get("/docs/*", httpSwagger.WrapHandler)

	log.Println("Server started at :8080")
	log.Println("Swagger UI: http://localhost:8080/docs/index.html")
	log.Fatal(http.ListenAndServe(":8080", r))
}