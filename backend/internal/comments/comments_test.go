package comments_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/s4na/tmp-solid-tanstack-go/backend/internal/auth"
	"github.com/s4na/tmp-solid-tanstack-go/backend/internal/comments"
	"github.com/s4na/tmp-solid-tanstack-go/backend/internal/posts"
	"github.com/s4na/tmp-solid-tanstack-go/backend/internal/storage"
)

func TestComments(t *testing.T) {
	path := filepath.Join(t.TempDir(), "blog.db")
	db, err := storage.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = db.Exec(`INSERT INTO posts (title,body,created_at,updated_at) VALUES ('title','body','now','now')`); err != nil {
		t.Fatal(err)
	}
	h := comments.New(db)
	a := auth.New("admin", "password", false)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /login", a.Login)
	mux.HandleFunc("GET /api/posts/{id}/comments", h.List)
	mux.HandleFunc("POST /api/posts/{id}/comments", a.Require(h.Create))
	mux.HandleFunc("DELETE /api/posts/{id}", a.Require(posts.New(db).Delete))
	call := func(method, path, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}
	if got := call("POST", "/api/posts/1/comments", `{"body":"hello","requestId":"11111111-1111-4111-8111-111111111111"}`, nil).Code; got != 401 {
		t.Fatalf("anonymous create: %d", got)
	}
	login := call("POST", "/login", `{"id":"admin","password":"password"}`, nil)
	if login.Code != 200 {
		t.Fatalf("login %d", login.Code)
	}
	cookie := login.Result().Cookies()[0]
	if got := call("POST", "/api/posts/1/comments", `{"body":" ","requestId":"11111111-1111-4111-8111-111111111111"}`, cookie).Code; got != 400 {
		t.Fatalf("empty: %d", got)
	}
	if got := call("POST", "/api/posts/99/comments", `{"body":"hello","requestId":"11111111-1111-4111-8111-111111111111"}`, cookie).Code; got != 404 {
		t.Fatalf("missing create: %d", got)
	}
	created := call("POST", "/api/posts/1/comments", `{"body":" hello ' OR 1=1 -- ","requestId":"11111111-1111-4111-8111-111111111111"}`, cookie)
	if created.Code != 201 {
		t.Fatalf("create: %d %s", created.Code, created.Body)
	}
	var c struct {
		ID   int64  `json:"id"`
		Body string `json:"body"`
	}
	if err = json.Unmarshal(created.Body.Bytes(), &c); err != nil || c.ID < 1 || c.Body != "hello ' OR 1=1 --" {
		t.Fatalf("created: %s %v", created.Body, err)
	}
	replayed := call("POST", "/api/posts/1/comments", `{"body":"hello ' OR 1=1 --","requestId":"11111111-1111-4111-8111-111111111111"}`, cookie)
	if replayed.Code != 201 || replayed.Body.String() != created.Body.String() {
		t.Fatalf("replay: %d %s", replayed.Code, replayed.Body)
	}
	conflict := call("POST", "/api/posts/1/comments", `{"body":"different","requestId":"11111111-1111-4111-8111-111111111111"}`, cookie)
	if conflict.Code != 409 {
		t.Fatalf("conflict: %d", conflict.Code)
	}
	listed := call("GET", "/api/posts/1/comments", "", nil)
	var rows []json.RawMessage
	if err = json.Unmarshal(listed.Body.Bytes(), &rows); err != nil || len(rows) != 1 {
		t.Fatalf("list: %d %s", listed.Code, listed.Body)
	}
	if got := call("GET", "/api/posts/99/comments", "", nil).Code; got != 404 {
		t.Fatalf("missing list: %d", got)
	}
	db.SetConnMaxLifetime(time.Nanosecond)
	if got := call("DELETE", "/api/posts/1", "", cookie).Code; got != 204 {
		t.Fatalf("delete post: %d", got)
	}
	var count int
	if err = db.QueryRow(`SELECT count(*) FROM comments`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("cascade count %d err %v", count, err)
	}
}
