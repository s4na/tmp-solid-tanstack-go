package comments

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
)

type Handler struct{ store *store }

func New(db *sql.DB) *Handler { return &Handler{store: &store{db: db}} }

var requestIDPattern = regexp.MustCompile(`^[a-f0-9]{8}-[a-f0-9]{4}-4[a-f0-9]{3}-[89ab][a-f0-9]{3}-[a-f0-9]{12}$`)
var errRequestConflict = errors.New("request id reused")

type comment struct {
	ID        int64  `json:"id"`
	PostID    int64  `json:"postId"`
	Body      string `json:"body"`
	CreatedAt string `json:"createdAt"`
}

func postID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		return 0, errors.New("invalid id")
	}
	return id, nil
}
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	id, err := postID(r)
	if err != nil {
		http.Error(w, "invalid id", 400)
		return
	}
	result, err := h.store.list(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "post not found", 404)
		return
	}
	if err != nil {
		http.Error(w, "database error", 500)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(result)
}
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	id, err := postID(r)
	if err != nil {
		http.Error(w, "invalid id", 400)
		return
	}
	var v struct {
		Body      string `json:"body"`
		RequestID string `json:"requestId"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 16384)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if d.Decode(&v) != nil {
		http.Error(w, "invalid JSON", 400)
		return
	}
	var extra any
	if d.Decode(&extra) != io.EOF {
		http.Error(w, "invalid JSON", 400)
		return
	}
	if !requestIDPattern.MatchString(v.RequestID) {
		http.Error(w, "invalid request id", 400)
		return
	}
	v.Body = strings.TrimSpace(v.Body)
	if len([]rune(v.Body)) == 0 || len([]rune(v.Body)) > 2000 {
		http.Error(w, "comment must be 1 to 2000 characters", 400)
		return
	}
	c, err := h.store.create(r.Context(), id, v.Body, v.RequestID)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "post not found", 404)
		return
	}
	if errors.Is(err, errRequestConflict) {
		http.Error(w, "request id reused", 409)
		return
	}
	if err != nil {
		http.Error(w, "database error", 500)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(201)
	_ = json.NewEncoder(w).Encode(c)
}
