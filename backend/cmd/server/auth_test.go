package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAdminAuthentication(t *testing.T) {
	a := newAuth("admin", "test-password", true)
	call := func(method, path, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		switch path {
		case "/login":
			a.login(w, r)
		case "/logout":
			a.logout(w, r)
		case "/session":
			a.status(w, r)
		case "/protected":
			a.require(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })(w, r)
		}
		return w
	}
	if got := call("POST", "/protected", "{}", nil).Code; got != http.StatusUnauthorized {
		t.Fatalf("anonymous write: %d", got)
	}
	if got := call("POST", "/login", `{"id":"admin","password":"wrong"}`, nil).Code; got != http.StatusUnauthorized {
		t.Fatalf("wrong credentials: %d", got)
	}
	login := call("POST", "/login", `{"id":"admin","password":"test-password"}`, nil)
	if login.Code != http.StatusOK {
		t.Fatalf("login: %d", login.Code)
	}
	cookies := login.Result().Cookies()
	if len(cookies) != 1 || !cookies[0].HttpOnly || !cookies[0].Secure || cookies[0].SameSite != http.SameSiteStrictMode {
		t.Fatalf("session cookie: %+v", cookies)
	}
	cookie := cookies[0]
	if got := call("POST", "/protected", "{}", cookie).Code; got != http.StatusNoContent {
		t.Fatalf("authenticated write: %d", got)
	}
	if got := call("GET", "/session", "", cookie).Body.String(); !strings.Contains(got, `"authenticated":true`) {
		t.Fatalf("session: %s", got)
	}
	if got := call("POST", "/logout", "", cookie).Code; got != http.StatusNoContent {
		t.Fatalf("logout: %d", got)
	}
	if got := call("POST", "/protected", "{}", cookie).Code; got != http.StatusUnauthorized {
		t.Fatalf("write after logout: %d", got)
	}
	r := httptest.NewRequest("POST", "/protected", strings.NewReader("{}"))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Sec-Fetch-Site", "cross-site")
	w := httptest.NewRecorder()
	a.require(func(http.ResponseWriter, *http.Request) { t.Fatal("cross-site request reached handler") })(w, r)
	if w.Code != http.StatusForbidden {
		t.Fatalf("cross-site: %d", w.Code)
	}
	empty := newAuth("", "", false)
	w = httptest.NewRecorder()
	r = httptest.NewRequest("POST", "/login", strings.NewReader(`{"id":"","password":""}`))
	r.Header.Set("Content-Type", "application/json")
	empty.login(w, r)
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("unconfigured login: %d", w.Code)
	}
}
func TestLoginRateLimit(t *testing.T) {
	a := newAuth("admin", "password", false)
	for i := 0; i < 11; i++ {
		r := httptest.NewRequest("POST", "/login", strings.NewReader(`{"id":"bad","password":"bad"}`))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		a.login(w, r)
		expected := http.StatusUnauthorized
		if i == 10 {
			expected = http.StatusTooManyRequests
		}
		if w.Code != expected {
			t.Fatalf("attempt %d: %d", i, w.Code)
		}
	}
	r := httptest.NewRequest("POST", "/login", strings.NewReader(`{"id":"admin","password":"password"}`))
	r.RemoteAddr = "192.0.2.99:1234"
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	a.login(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("other client login: %d", w.Code)
	}
}
