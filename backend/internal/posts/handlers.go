package posts

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
)

type post struct {
	ID        int64  `json:"id"`
	Title     string `json:"title"`
	Body      string `json:"body"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}
type Handler struct{ store *store }

func New(db *sql.DB) *Handler { return &Handler{store: &store{db: db}} }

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
func (s *Handler) List(w http.ResponseWriter, r *http.Request) {
	result, err := s.store.list(r.Context())
	if err != nil {
		http.Error(w, "database error", 500)
		return
	}
	respond(w, 200, result)
}
func (s *Handler) Get(w http.ResponseWriter, r *http.Request) {
	n, err := id(r)
	if err != nil {
		http.Error(w, "invalid id", 400)
		return
	}
	p, err := s.store.get(r.Context(), n)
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
func (s *Handler) Create(w http.ResponseWriter, r *http.Request) {
	v, ok := input(w, r)
	if !ok {
		return
	}
	p, err := s.store.create(r.Context(), v)
	if err != nil {
		http.Error(w, "database error", 500)
		return
	}
	respond(w, 201, p)
}
func (s *Handler) Update(w http.ResponseWriter, r *http.Request) {
	n, err := id(r)
	if err != nil {
		http.Error(w, "invalid id", 400)
		return
	}
	v, ok := input(w, r)
	if !ok {
		return
	}
	err = s.store.update(r.Context(), n, v)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "post not found", 404)
		return
	}
	if err != nil {
		http.Error(w, "database error", 500)
		return
	}
	s.Get(w, r)
}
func (s *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	n, err := id(r)
	if err != nil {
		http.Error(w, "invalid id", 400)
		return
	}
	err = s.store.delete(r.Context(), n)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "post not found", 404)
		return
	}
	if err != nil {
		http.Error(w, "database error", 500)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
