package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestPasswordWorkLimit(t *testing.T) {
	entered, release := make(chan struct{}, cap(passwordSlots)), make(chan struct{})
	done := make(chan int, cap(passwordSlots))
	handler := limitPasswordWork(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		entered <- struct{}{}
		<-release
		w.WriteHeader(http.StatusNoContent)
	}))
	for range cap(passwordSlots) {
		go func() {
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/login", nil))
			done <- w.Code
		}()
	}
	for range cap(passwordSlots) {
		<-entered
	}
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/register", nil))
	close(release)
	for range cap(passwordSlots) {
		if got := <-done; got != 204 {
			t.Errorf("admitted request: %d", got)
		}
	}
	if w.Code != 429 || w.Header().Get("Retry-After") != "1" {
		t.Fatalf("overload response: %d, %s", w.Code, w.Body)
	}
	w = httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/password", nil))
	if w.Code != 204 {
		t.Fatalf("released capacity unavailable: %d", w.Code)
	}
}

func TestRegistrationProtection(t *testing.T) {
	r := newAuthHandler(func(context.Context, Registration) (int64, error) { return 1, nil }, nil, nil)
	response := httptest.NewRecorder()
	r.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/csrf", nil))
	cookies := response.Result().Cookies()
	if response.Code != http.StatusOK || len(cookies) != 1 {
		t.Fatal("CSRF endpoint did not issue a cookie")
	}
	cookie := cookies[0]
	if !cookie.Secure || !cookie.HttpOnly || cookie.Path != "/" || cookie.SameSite != http.SameSiteLaxMode {
		t.Fatal("incorrect CSRF cookie attributes")
	}

	for _, tc := range []struct {
		token, origin string
		status        int
	}{
		{"", "", http.StatusForbidden},
		{cookie.Value, "https://elsewhere.example", http.StatusForbidden},
		{cookie.Value, "https://localhost", http.StatusCreated},
	} {
		request := httptest.NewRequest(http.MethodPost, "https://localhost/register", strings.NewReader(`{"email":"customer@example.com"}`))
		request.Header.Set("Content-Type", "application/json")
		request.Header.Set("X-CSRF-Token", tc.token)
		request.Header.Set("Origin", tc.origin)
		request.AddCookie(cookie)
		response := httptest.NewRecorder()
		r.ServeHTTP(response, request)
		if response.Code != tc.status {
			t.Fatalf("got status %d, want %d", response.Code, tc.status)
		}
	}
}

func TestLimitAuthAttempts(t *testing.T) {
	var l limiter
	now := time.Now()
	account := tokenDigest("test@example.com")
	for i := range 5 {
		if !l.allow("127.0.0.1", account, now) {
			t.Fatalf("attempt %d blocked", i+1)
		}
	}
	if l.allow("127.0.0.2", account, now) || !l.allow("127.0.0.2", account, now.Add(10*time.Minute)) {
		t.Fatal("incorrect account limit or reset")
	}
	for i := range 19 {
		if !l.allow("127.0.0.2", tokenDigest(string(rune('a'+i))), now.Add(10*time.Minute)) {
			t.Fatalf("attempt %d blocked", i+2)
		}
	}
	if l.allow("127.0.0.2", tokenDigest("another@example.com"), now.Add(10*time.Minute)) {
		t.Fatal("IP limit did not block request")
	}
}

func TestOptionalSession(t *testing.T) {
	router := newAuthHandler(nil, &Sessions{}, nil)
	for _, test := range []struct {
		path   string
		status int
	}{
		{"/session", http.StatusUnauthorized},
		{"/session?optional=true", http.StatusOK},
	} {
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, test.path, nil))
		if response.Code != test.status || test.status == http.StatusOK && strings.TrimSpace(response.Body.String()) != "null" {
			t.Fatalf("%s returned %d %s", test.path, response.Code, response.Body)
		}
	}
}

func TestLoginBackoff(t *testing.T) {
	var l limiter
	key := tokenDigest("account")
	now := time.Now()
	l.allow("address", key, now)
	l.loginResult(key, now, false)
	if l.loginReady(key, now) || !l.loginReady(key, now.Add(time.Second)) {
		t.Fatal("first failed login must delay the next attempt")
	}
	now = now.Add(time.Second)
	l.loginResult(key, now, false)
	if l.loginReady(key, now.Add(time.Second)) || !l.loginReady(key, now.Add(2*time.Second)) {
		t.Fatal("second delay must increase")
	}
	l.loginResult(key, now, true)
	if !l.loginReady(key, now) {
		t.Fatal("success must clear the delay")
	}
}
