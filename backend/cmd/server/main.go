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

	_ "modernc.org/sqlite"
)

type task struct {
	ID        int64  `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}
type server struct{ db *sql.DB }

func (s *server) list(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db.QueryContext(r.Context(), `SELECT id, title, completed FROM tasks ORDER BY id DESC`)
	if err != nil {
		http.Error(w, "database error", 500)
		return
	}
	defer rows.Close()
	tasks := []task{}
	for rows.Next() {
		var t task
		if err := rows.Scan(&t.ID, &t.Title, &t.Completed); err != nil {
			http.Error(w, "database error", 500)
			return
		}
		tasks = append(tasks, t)
	}
	if rows.Err() != nil {
		http.Error(w, "database error", 500)
		return
	}
	respond(w, 200, tasks)
}
func (s *server) get(w http.ResponseWriter, r *http.Request) {
	t, err := s.find(r)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "task not found", 404)
		return
	}
	if err != nil {
		http.Error(w, "invalid task or database error", 400)
		return
	}
	respond(w, 200, t)
}
func (s *server) find(r *http.Request) (task, error) {
	var t task
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		return t, fmt.Errorf("invalid id")
	}
	err = s.db.QueryRowContext(r.Context(), `SELECT id,title,completed FROM tasks WHERE id=?`, id).Scan(&t.ID, &t.Title, &t.Completed)
	return t, err
}
func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		http.Error(w, "invalid JSON", 400)
		return false
	}
	var extra any
	if d.Decode(&extra) != io.EOF {
		http.Error(w, "invalid JSON", 400)
		return false
	}
	return true
}
func (s *server) create(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Title string `json:"title"`
	}
	if !decode(w, r, &in) {
		return
	}
	in.Title = strings.TrimSpace(in.Title)
	if in.Title == "" || len([]rune(in.Title)) > 200 {
		http.Error(w, "title must contain 1 to 200 characters", 400)
		return
	}
	result, err := s.db.ExecContext(r.Context(), `INSERT INTO tasks(title,completed) VALUES (?,0)`, in.Title)
	if err != nil {
		http.Error(w, "database error", 500)
		return
	}
	id, err := result.LastInsertId()
	if err != nil {
		http.Error(w, "database error", 500)
		return
	}
	respond(w, 201, task{ID: id, Title: in.Title})
}
func (s *server) update(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Completed *bool `json:"completed"`
	}
	if !decode(w, r, &in) {
		return
	}
	if in.Completed == nil {
		http.Error(w, "completed is required", 400)
		return
	}
	t, err := s.find(r)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "task not found", 404)
		return
	}
	if err != nil {
		http.Error(w, "invalid task or database error", 400)
		return
	}
	_, err = s.db.ExecContext(r.Context(), `UPDATE tasks SET completed=? WHERE id=?`, *in.Completed, t.ID)
	if err != nil {
		http.Error(w, "database error", 500)
		return
	}
	t.Completed = *in.Completed
	respond(w, 200, t)
}
func respond(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func main() {
	path := os.Getenv("TASK_DB_PATH")
	if path == "" {
		path = "tasks.db"
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if _, err = db.Exec(`CREATE TABLE IF NOT EXISTS tasks (id INTEGER PRIMARY KEY AUTOINCREMENT, title TEXT NOT NULL, completed INTEGER NOT NULL DEFAULT 0)`); err != nil {
		log.Fatal(err)
	}
	s := &server{db}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/tasks", s.list)
	mux.HandleFunc("POST /api/tasks", s.create)
	mux.HandleFunc("GET /api/tasks/{id}", s.get)
	mux.HandleFunc("PATCH /api/tasks/{id}", s.update)
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	log.Printf("listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
