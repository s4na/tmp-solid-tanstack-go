package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

type post struct {
	ID        int64  `json:"id"`
	Title     string `json:"title"`
	Body      string `json:"body"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}
type server struct{ db *sql.DB }
type postInput struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

func respond(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func input(w http.ResponseWriter, r *http.Request) (postInput, bool) {
	var value postInput
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if d.Decode(&value) != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return value, false
	}
	var extra any
	if d.Decode(&extra) != io.EOF {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return value, false
	}
	value.Title = strings.TrimSpace(value.Title)
	value.Body = strings.TrimSpace(value.Body)
	if len([]rune(value.Title)) == 0 || len([]rune(value.Title)) > 200 || value.Body == "" {
		http.Error(w, "title must be 1 to 200 characters and body is required", http.StatusBadRequest)
		return value, false
	}
	return value, true
}
func id(r *http.Request) (int64, error) {
	v, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || v < 1 {
		return 0, fmt.Errorf("invalid id")
	}
	return v, nil
}
func (s *server) list(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db.QueryContext(r.Context(), `SELECT id,title,body,created_at,updated_at FROM posts ORDER BY id DESC`)
	if err != nil {
		http.Error(w, "database error", 500)
		return
	}
	defer rows.Close()
	result := []post{}
	for rows.Next() {
		var p post
		if rows.Scan(&p.ID, &p.Title, &p.Body, &p.CreatedAt, &p.UpdatedAt) != nil {
			http.Error(w, "database error", 500)
			return
		}
		result = append(result, p)
	}
	if rows.Err() != nil {
		http.Error(w, "database error", 500)
		return
	}
	respond(w, 200, result)
}
func (s *server) get(w http.ResponseWriter, r *http.Request) {
	n, err := id(r)
	if err != nil {
		http.Error(w, "invalid id", 400)
		return
	}
	var p post
	err = s.db.QueryRowContext(r.Context(), `SELECT id,title,body,created_at,updated_at FROM posts WHERE id=?`, n).Scan(&p.ID, &p.Title, &p.Body, &p.CreatedAt, &p.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "post not found", 404)
		return
	}
	if err != nil {
		http.Error(w, "database error", 500)
		return
	}
	respond(w, 200, p)
}
func (s *server) create(w http.ResponseWriter, r *http.Request) {
	v, ok := input(w, r)
	if !ok {
		return
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	result, err := s.db.ExecContext(r.Context(), `INSERT INTO posts(title,body,created_at,updated_at) VALUES(?,?,?,?)`, v.Title, v.Body, now, now)
	if err != nil {
		http.Error(w, "database error", 500)
		return
	}
	n, err := result.LastInsertId()
	if err != nil {
		http.Error(w, "database error", 500)
		return
	}
	respond(w, 201, post{ID: n, Title: v.Title, Body: v.Body, CreatedAt: now, UpdatedAt: now})
}
func (s *server) update(w http.ResponseWriter, r *http.Request) {
	n, err := id(r)
	if err != nil {
		http.Error(w, "invalid id", 400)
		return
	}
	v, ok := input(w, r)
	if !ok {
		return
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	result, err := s.db.ExecContext(r.Context(), `UPDATE posts SET title=?,body=?,updated_at=? WHERE id=?`, v.Title, v.Body, now, n)
	if err != nil {
		http.Error(w, "database error", 500)
		return
	}
	count, err := result.RowsAffected()
	if err != nil {
		http.Error(w, "database error", 500)
		return
	}
	if count == 0 {
		http.Error(w, "post not found", 404)
		return
	}
	s.get(w, r)
}
func (s *server) delete(w http.ResponseWriter, r *http.Request) {
	n, err := id(r)
	if err != nil {
		http.Error(w, "invalid id", 400)
		return
	}
	result, err := s.db.ExecContext(r.Context(), `DELETE FROM posts WHERE id=?`, n)
	if err != nil {
		http.Error(w, "database error", 500)
		return
	}
	count, err := result.RowsAffected()
	if err != nil {
		http.Error(w, "database error", 500)
		return
	}
	if count == 0 {
		http.Error(w, "post not found", 404)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
func main() {
	path := os.Getenv("BLOG_DB_PATH")
	if path == "" {
		path = "blog.db"
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if _, err = db.Exec(`CREATE TABLE IF NOT EXISTS posts (id INTEGER PRIMARY KEY AUTOINCREMENT, title TEXT NOT NULL, body TEXT NOT NULL, created_at TEXT NOT NULL, updated_at TEXT NOT NULL)`); err != nil {
		log.Fatal(err)
	}
	s := &server{db}
	mux := http.NewServeMux()
	auth := newAuth(os.Getenv("BLOG_ADMIN_ID"), os.Getenv("BLOG_ADMIN_PASSWORD"), os.Getenv("BLOG_COOKIE_SECURE") == "true")
	mux.HandleFunc("POST /api/auth/login", auth.login)
	mux.HandleFunc("GET /api/auth/session", auth.status)
	mux.HandleFunc("POST /api/auth/logout", auth.logout)
	mux.HandleFunc("GET /api/posts", s.list)
	mux.HandleFunc("POST /api/posts", auth.require(s.create))
	mux.HandleFunc("GET /api/posts/{id}", s.get)
	mux.HandleFunc("PUT /api/posts/{id}", auth.require(s.update))
	mux.HandleFunc("DELETE /api/posts/{id}", auth.require(s.delete))
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	log.Printf("listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
