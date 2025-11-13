package handlers

import (
	"bytes"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"api-test/internal/store"

	"github.com/gin-gonic/gin"
	_ "modernc.org/sqlite"
)

func newTestServer(t *testing.T) (*gin.Engine, func()) {
	t.Helper()
	// temp DB file
	dbfile := "test.db"
	_ = os.Remove(dbfile)
	db, err := sql.Open("sqlite", dbfile)
	if err != nil {
		t.Fatal(err)
	}
	// run migration inline
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS tasks(id INTEGER PRIMARY KEY AUTOINCREMENT, title TEXT NOT NULL, done INTEGER NOT NULL DEFAULT 0);`); err != nil {
		t.Fatal(err)
	}
	h := &TaskHandler{SQL: store.NewSQLStore(db)}

	r := gin.New()
	r.POST("/tasks", h.Create)

	cleanup := func() { db.Close(); os.Remove(dbfile) }
	return r, cleanup
}

func TestCreateTask(t *testing.T) {
	r, cleanup := newTestServer(t)
	defer cleanup()

	body := bytes.NewBufferString(`{"title":"T"}`)
	req := httptest.NewRequest(http.MethodPost, "/tasks", body)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d, body=%s", w.Code, w.Body.String())
	}
}

func TestCreateTask_BadJSON(t *testing.T) {
	r, cleanup := newTestServer(t)
	defer cleanup()

	req := httptest.NewRequest(http.MethodPost, "/tasks", bytes.NewBufferString(`{`)) // malformed JSON
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 for bad JSON, got %d, body=%s", w.Code, w.Body.String())
	}
}

func TestCreateTask_MissingTitle(t *testing.T) {
	r, cleanup := newTestServer(t)
	defer cleanup()

	// Assuming handler validates empty title; adjust if your handler allows empty
	req := httptest.NewRequest(http.MethodPost, "/tasks", bytes.NewBufferString(`{"title":""}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest && w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected validation failure (400/422), got %d, body=%s", w.Code, w.Body.String())
	}
}
