package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"io"
	"mime"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

const sessionCookie = "blog_session"
const sessionDuration = 12 * time.Hour

type Manager struct {
	mu           sync.Mutex
	idHash       [32]byte
	passwordHash [32]byte
	enabled      bool
	secure       bool
	sessions     map[string]time.Time
	attempts     map[string][]time.Time
}

func New(id, password string, secure bool) *Manager {
	return &Manager{idHash: sha256.Sum256([]byte(id)), passwordHash: sha256.Sum256([]byte(password)), enabled: id != "" && password != "", secure: secure, sessions: make(map[string]time.Time), attempts: make(map[string][]time.Time)}
}
func (a *Manager) authorized(r *http.Request) bool {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil {
		return false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	now := time.Now()
	expires, ok := a.sessions[cookie.Value]
	if ok && !now.Before(expires) {
		delete(a.sessions, cookie.Value)
		return false
	}
	return ok
}
func jsonRequest(w http.ResponseWriter, r *http.Request) bool {
	contentType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || contentType != "application/json" {
		http.Error(w, "content type must be application/json", http.StatusUnsupportedMediaType)
		return false
	}
	if strings.EqualFold(r.Header.Get("Sec-Fetch-Site"), "cross-site") {
		http.Error(w, "cross-site request rejected", http.StatusForbidden)
		return false
	}
	return true
}
func (a *Manager) Login(w http.ResponseWriter, r *http.Request) {
	if !jsonRequest(w, r) {
		return
	}
	if !a.enabled {
		http.Error(w, "admin login is not configured", http.StatusServiceUnavailable)
		return
	}
	var v struct {
		ID       string `json:"id"`
		Password string `json:"password"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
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
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	a.mu.Lock()
	now := time.Now()
	for key, times := range a.attempts {
		if len(times) == 0 || now.Sub(times[len(times)-1]) >= time.Minute {
			delete(a.attempts, key)
		}
	}
	times := a.attempts[host]
	recent := times[:0]
	for _, t := range times {
		if now.Sub(t) < time.Minute {
			recent = append(recent, t)
		}
	}
	if len(recent) >= 10 || (len(recent) == 0 && len(a.attempts) >= 10000) {
		a.mu.Unlock()
		http.Error(w, "too many login attempts", http.StatusTooManyRequests)
		return
	}
	a.attempts[host] = append(recent, now)
	a.mu.Unlock()
	idHash := sha256.Sum256([]byte(v.ID))
	passwordHash := sha256.Sum256([]byte(v.Password))
	valid := subtle.ConstantTimeCompare(idHash[:], a.idHash[:]) & subtle.ConstantTimeCompare(passwordHash[:], a.passwordHash[:])
	if valid != 1 {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}
	token := make([]byte, 32)
	if _, err := rand.Read(token); err != nil {
		http.Error(w, "session error", 500)
		return
	}
	value := base64.RawURLEncoding.EncodeToString(token)
	a.mu.Lock()
	for k, expiry := range a.sessions {
		if !now.Before(expiry) {
			delete(a.sessions, k)
		}
	}
	a.sessions[value] = now.Add(sessionDuration)
	a.mu.Unlock()
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: value, Path: "/", HttpOnly: true, Secure: a.secure, SameSite: http.SameSiteStrictMode, MaxAge: int(sessionDuration.Seconds())})
	respond(w, 200, map[string]bool{"authenticated": true})
}
func respond(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func (a *Manager) Status(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	respond(w, 200, map[string]bool{"authenticated": a.authorized(r)})
}
func (a *Manager) Logout(w http.ResponseWriter, r *http.Request) {
	if !jsonRequest(w, r) {
		return
	}
	cookie, err := r.Cookie(sessionCookie)
	if err == nil {
		a.mu.Lock()
		delete(a.sessions, cookie.Value)
		a.mu.Unlock()
	}
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: "", Path: "/", HttpOnly: true, Secure: a.secure, SameSite: http.SameSiteStrictMode, MaxAge: -1})
	w.WriteHeader(http.StatusNoContent)
}
func (a *Manager) Require(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !jsonRequest(w, r) {
			return
		}
		if !a.authorized(r) {
			http.Error(w, "login required", http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}
