package main

import (
	"log"
	"net/http"

	"example.com/pz14-dbopt/internal/db"
	"example.com/pz14-dbopt/internal/notes"
)

func main() {
	dbConn, err := db.Open()
	if err != nil {
		log.Fatal("db connect:", err)
	}
	defer dbConn.Close()

	repo, err := notes.NewRepo(dbConn)
	if err != nil {
		log.Fatal("repo:", err)
	}
	defer repo.Close()

	h := notes.NewHandler(repo)

	mux := http.NewServeMux()
	mux.Handle("/api/v1/notes", h.Routes())

	log.Println("Server on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}