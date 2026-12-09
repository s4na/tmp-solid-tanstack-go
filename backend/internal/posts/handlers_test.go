package posts

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	_ "modernc.org/sqlite"
)

func TestPostCRUD(t *testing.T) {
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "blog.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = db.Exec(`CREATE TABLE posts (id INTEGER PRIMARY KEY AUTOINCREMENT, title TEXT NOT NULL, body TEXT NOT NULL, created_at TEXT NOT NULL, updated_at TEXT NOT NULL)`)
	if err != nil {
		t.Fatal(err)
	}
	s := New(db)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/posts", s.Create)
	mux.HandleFunc("GET /api/posts", s.List)
	mux.HandleFunc("GET /api/posts/{id}", s.Get)
	mux.HandleFunc("PUT /api/posts/{id}", s.Update)
	mux.HandleFunc("DELETE /api/posts/{id}", s.Delete)
	call := func(method, path, body string) *httptest.ResponseRecorder {
		t.Helper()
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
		return w
	}
	invalid := call("POST", "/api/posts", `{"title":" ","body":"hello"}`)
	if invalid.Code != 400 {
		t.Fatalf("invalid post: %d", invalid.Code)
	}
	created := call("POST", "/api/posts", `{"title":" first ","body":"hello"}`)
	if created.Code != 201 {
		t.Fatalf("create: %d %s", created.Code, created.Body)
	}
	var p post
	if err := json.Unmarshal(created.Body.Bytes(), &p); err != nil {
		t.Fatal(err)
	}
	if p.ID != 1 || p.Title != "first" || p.Body != "hello" || p.CreatedAt == "" {
		t.Fatalf("created post: %+v", p)
	}
	listed := call("GET", "/api/posts", "")
	var posts []post
	if err := json.Unmarshal(listed.Body.Bytes(), &posts); err != nil || len(posts) != 1 || posts[0].ID != p.ID {
		t.Fatalf("list: %d %s", listed.Code, listed.Body)
	}
	updated := call("PUT", "/api/posts/1", `{"title":"second","body":"updated"}`)
	var changed post
	if err := json.Unmarshal(updated.Body.Bytes(), &changed); err != nil || updated.Code != 200 || changed.Title != "second" || changed.Body != "updated" || changed.CreatedAt != p.CreatedAt {
		t.Fatalf("update: %d %s", updated.Code, updated.Body)
	}
	got := call("GET", "/api/posts/1", "")
	if got.Code != 200 || !strings.Contains(got.Body.String(), "updated") {
		t.Fatalf("get: %d %s", got.Code, got.Body)
	}
	deleted := call("DELETE", "/api/posts/1", "")
	if deleted.Code != 204 {
		t.Fatalf("delete: %d", deleted.Code)
	}
	if missing := call("GET", "/api/posts/1", ""); missing.Code != 404 {
		t.Fatalf("deleted post: %d", missing.Code)
	}
	if missing := call("DELETE", "/api/posts/1", ""); missing.Code != 404 {
		t.Fatalf("delete missing: %d", missing.Code)
	}
}
