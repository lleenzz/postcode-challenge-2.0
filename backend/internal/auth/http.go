package auth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	csrfCookie    = "__Host-postpremium-csrf"
	sessionCookie = "__Host-postpremium-session"
)

type authSessions interface {
	Login(context.Context, string, string, string) (string, error)
	Current(context.Context, string) (User, error)
	LogoutAll(context.Context, string) error
}

type authHandler struct {
	register func(context.Context, Registration) (int64, error)
	sessions authSessions
	limiter  limiter
}

func Routes(pool *pgxpool.Pool, reset *PasswordReset) http.Handler {
	return newAuthHandler(NewService(pool).Register, &Sessions{repository: postgresRepository{pool: pool}}, reset)
}

func newAuthHandler(register func(context.Context, Registration) (int64, error), sessions authSessions, reset *PasswordReset) http.Handler {
	h := &authHandler{register: register, sessions: sessions}
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			next.ServeHTTP(w, r)
		})
	})
	r.Get("/csrf", h.csrf)
	r.With(h.protect, limitPasswordWork).Post("/register", h.registration)
	r.With(h.protect, limitPasswordWork).Post("/login", h.login)
	r.Get("/session", h.current)
	r.With(h.protect).Post("/logout", h.logout)
	registerPasswordResetRoutes(r, reset)
	return r
}

func (h *authHandler) csrf(w http.ResponseWriter, r *http.Request) {
	token := cookieValue(r, csrfCookie)
	if token == "" {
		token = rand.Text()
		setCookie(w, csrfCookie, token, int(sessionTTL/time.Second))
	}
	respond(w, http.StatusOK, map[string]string{"token": token, "consentVersion": RegistrationConsentVersion})
}

func (h *authHandler) protect(next http.Handler) http.Handler {
	origin := http.NewCrossOriginProtection()
	origin.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fail(w, http.StatusForbidden, "invalid_csrf", "CSRF verification failed")
	}))
	return origin.Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := cookieValue(r, csrfCookie)
		if token == "" || subtle.ConstantTimeCompare([]byte(token), []byte(r.Header.Get("X-CSRF-Token"))) != 1 {
			fail(w, http.StatusForbidden, "invalid_csrf", "CSRF verification failed")
			return
		}
		next.ServeHTTP(w, r)
	}))
}

type credentials struct {
	Email               string `json:"email"`
	Password            string `json:"password"`
	PersonalDataConsent bool   `json:"personalDataConsent"`
	ConsentVersion      string `json:"consentVersion"`
}

func (h *authHandler) readCredentials(w http.ResponseWriter, r *http.Request) (credentials, bool) {
	var input credentials
	if !readAuthBody(w, r, &input) || !allowAuthAttempt(w, r, &h.limiter, input.Email) {
		return input, false
	}
	return input, true
}

func readAuthBody(w http.ResponseWriter, r *http.Request, input any) bool {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		fail(w, http.StatusUnsupportedMediaType, "invalid_content_type", "Expected JSON request")
		return false
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	decoder.DisallowUnknownFields()
	if decoder.Decode(input) != nil || decoder.Decode(new(any)) != io.EOF {
		fail(w, http.StatusBadRequest, "invalid_request", "Invalid request body")
		return false
	}
	return true
}

func allowAuthAttempt(w http.ResponseWriter, r *http.Request, limits *limiter, email string) bool {
	addr := clientIP(r)
	emailKey := tokenDigest(strings.ToLower(strings.TrimSpace(email)))
	if !limits.allow(addr, emailKey, time.Now()) {
		w.Header().Set("Retry-After", "600")
		fail(w, http.StatusTooManyRequests, "rate_limited", "Try again later")
		return false
	}
	return true
}

func (h *authHandler) registration(w http.ResponseWriter, r *http.Request) {
	input, ok := h.readCredentials(w, r)
	if !ok {
		return
	}
	_, err := h.register(r.Context(), Registration(input))
	switch {
	case err == nil:
		respond(w, http.StatusCreated, map[string]bool{"created": true})
	case errors.Is(err, ErrEmailInUse):
		fail(w, http.StatusConflict, "registration_conflict", "Registration could not be completed")
	case errors.Is(err, ErrConsentRequired), errors.Is(err, ErrInvalidPassword), errors.Is(err, ErrInvalidEmail):
		fail(w, http.StatusBadRequest, "invalid_registration", "Check registration details and consent")
	default:
		internalError(w)
	}
}

func (h *authHandler) login(w http.ResponseWriter, r *http.Request) {
	input, ok := h.readCredentials(w, r)
	if !ok {
		return
	}
	key := tokenDigest(strings.ToLower(strings.TrimSpace(input.Email)))
	if !h.limiter.loginReady(key, time.Now()) {
		fail(w, 429, "rate_limited", "Try again later")
		return
	}
	token, err := h.sessions.Login(r.Context(), input.Email, input.Password, cookieValue(r, sessionCookie))
	if err == nil || errors.Is(err, ErrUnauthenticated) {
		h.limiter.loginResult(key, time.Now(), err == nil)
	}
	if !sessionOK(w, err) {
		return
	}
	setCookie(w, sessionCookie, token, int(sessionTTL/time.Second))
	w.WriteHeader(http.StatusNoContent)
}

func (h *authHandler) current(w http.ResponseWriter, r *http.Request) {
	user, err := h.sessions.Current(r.Context(), cookieValue(r, sessionCookie))
	if errors.Is(err, ErrUnauthenticated) && r.URL.RawQuery == "optional=true" {
		respond(w, http.StatusOK, nil)
		return
	}
	if sessionOK(w, err) {
		respond(w, http.StatusOK, user)
	}
}

func (h *authHandler) logout(w http.ResponseWriter, r *http.Request) {
	if sessionOK(w, h.sessions.LogoutAll(r.Context(), cookieValue(r, sessionCookie))) {
		setCookie(w, sessionCookie, "", -1)
		w.WriteHeader(http.StatusNoContent)
	}
}

func sessionOK(w http.ResponseWriter, err error) bool {
	if errors.Is(err, ErrUnauthenticated) {
		fail(w, http.StatusUnauthorized, "unauthenticated", "Authentication required")
	} else if err != nil {
		internalError(w)
	}
	return err == nil
}

func cookieValue(r *http.Request, name string) string {
	cookie, err := r.Cookie(name)
	if err != nil {
		return ""
	}
	return cookie.Value
}

func setCookie(w http.ResponseWriter, name, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name: name, Value: value, Path: "/", MaxAge: maxAge,
		Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode,
	})
}

func internalError(w http.ResponseWriter) {
	fail(w, http.StatusInternalServerError, "internal_error", "Request could not be completed")
}

func fail(w http.ResponseWriter, status int, code, message string) {
	respond(w, status, map[string]any{"error": map[string]string{"code": code, "message": message}})
}

func respond(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

const maxRateLimitKeys = 10_000

type limiter struct {
	mu        sync.Mutex
	start     time.Time
	ips       map[string]int
	accounts  map[[32]byte]int
	failures  map[[32]byte]loginFailure
	lastAlert time.Time
}

func (l *limiter) allow(ip string, email [32]byte, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if now.Sub(l.start) >= 10*time.Minute {
		l.start = now
		l.ips = make(map[string]int)
		l.accounts = make(map[[32]byte]int)
		l.failures = make(map[[32]byte]loginFailure)
	}
	ipCount, knownIP := l.ips[ip]
	accountCount, knownAccount := l.accounts[email]
	if ipCount >= 20 || (!knownIP && len(l.ips) >= maxRateLimitKeys) ||
		(!knownAccount && len(l.accounts) >= maxRateLimitKeys) {
		return false
	}
	l.ips[ip]++
	if accountCount >= 5 {
		return false
	}
	l.accounts[email]++
	return true
}

type loginFailure struct {
	count int
	until time.Time
}

func (l *limiter) loginReady(key [32]byte, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return !now.Before(l.failures[key].until)
}

func (l *limiter) loginResult(key [32]byte, now time.Time, success bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if success {
		delete(l.failures, key)
		return
	}
	failure := l.failures[key]
	failure.count++
	if failure.count >= 3 && now.Sub(l.lastAlert) >= time.Minute {
		slog.Warn("repeated failed login attempts")
		l.lastAlert = now
	}
	failure.until = now.Add(time.Second << min(failure.count-1, 6))
	l.failures[key] = failure
}
