package integration

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"

	"pz16/internal/db"
	"pz16/internal/httpapi"
	"pz16/internal/repo"
	"pz16/internal/service"
)

func newServer(t *testing.T, dsn string) *httptest.Server {
	t.Helper()
	dbx, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	db.MustApplyMigrations(dbx)

	r := gin.Default()
	svc := service.Service{Notes: repo.NoteRepo{DB: dbx}}
	httpapi.Router{Svc: &svc}.Register(r)

	return httptest.NewServer(r)
}

func TestCreateAndGetNote(t *testing.T) {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		t.Skip("DB_DSN not set (use `docker compose up -d` and `DB_DSN=... go test -v ./integration/...`)")
	}
	srv := newServer(t, dsn)
	defer srv.Close()

	// 1) Create
	resp, err := http.Post(srv.URL+"/notes", "application/json",
		strings.NewReader(`{"title":"Hello","content":"World"}`))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("status %d != 201", resp.StatusCode)
	}
	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	var created map[string]any
	_ = json.Unmarshal(body, &created)
	id := int64(created["id"].(float64))

	// 2) Get
	resp2, err := http.Get(fmt.Sprintf("%s/notes/%d", srv.URL, id))
	if err != nil {
		t.Fatal(err)
	}
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("status %d != 200", resp2.StatusCode)
	}
}