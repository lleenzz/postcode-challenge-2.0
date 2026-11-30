package auth

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/quotedprintable"
	"net/http"
	"net/http/httptest"
	"testing"
)

func resetRequest(t *testing.T, router http.Handler, path string, body map[string]string, csrf bool) *httptest.ResponseRecorder {
	t.Helper()
	payload, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(payload))
	request.Header.Set("Content-Type", "application/json")
	if csrf {
		request.AddCookie(&http.Cookie{Name: csrfCookie, Value: "reset-test-csrf"})
		request.Header.Set("X-CSRF-Token", "reset-test-csrf")
	}
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	return response
}

func TestPasswordResetRequest(t *testing.T) {
	reset := &PasswordReset{queue: make(chan string, 1)}
	router := newAuthHandler(nil, nil, reset)
	path := "/password-reset/request"
	body := map[string]string{"email": " TEST@example.com "}
	for _, test := range []struct {
		name string
		csrf bool
		want int
	}{
		{"missing CSRF", false, http.StatusForbidden},
		{"queued", true, http.StatusAccepted},
		{"queue full", true, http.StatusServiceUnavailable},
	} {
		t.Run(test.name, func(t *testing.T) {
			if response := resetRequest(t, router, path, body, test.csrf); response.Code != test.want {
				t.Fatalf("status %d, want %d", response.Code, test.want)
			}
		})
	}
	if email := <-reset.queue; email != "test@example.com" {
		t.Fatalf("unexpected queue entry %q", email)
	}
	for range 3 {
		if response := resetRequest(t, router, path, body, true); response.Code != http.StatusAccepted {
			t.Fatalf("request status %d", response.Code)
		}
		<-reset.queue
	}
	if response := resetRequest(t, router, path, body, true); response.Code != http.StatusTooManyRequests {
		t.Fatalf("rate limit status %d", response.Code)
	}
	if response := resetRequest(t, newAuthHandler(nil, nil, nil), path, body, true); response.Code != http.StatusServiceUnavailable {
		t.Fatalf("unconfigured reset status %d", response.Code)
	}
}

func TestPasswordResetConfirmValidation(t *testing.T) {
	router := newAuthHandler(nil, nil, &PasswordReset{})
	path := "/password-reset/confirm"
	body := map[string]string{
		"email":    "test@example.com",
		"code":     "000123",
		"password": "fixture-new-password",
	}
	if response := resetRequest(t, router, path, body, false); response.Code != http.StatusForbidden {
		t.Fatalf("missing CSRF status %d", response.Code)
	}
	for _, code := range []string{"", "12345", "00012a", "1234567"} {
		body["code"] = code
		if response := resetRequest(t, router, path, body, true); response.Code != http.StatusBadRequest {
			t.Fatalf("invalid code status %d", response.Code)
		}
	}
	body["code"] = "000123"
	body["password"] = "short"
	if response := resetRequest(t, router, path, body, true); response.Code != http.StatusBadRequest {
		t.Fatalf("short password status %d", response.Code)
	}
}

func TestNewPasswordReset(t *testing.T) {
	if reset, err := NewPasswordReset(nil, "", nil); reset != nil || err != nil {
		t.Fatal("expected password reset to stay disabled without SMTP")
	}
	mailer, err := NewResetMailer("smtp.example.com:587", "fixture", "fixture", "account@example.com", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := NewPasswordReset(nil, "short-secret", mailer); err == nil {
		t.Fatal("expected an error for a short secret")
	}
	reset, err := NewPasswordReset(nil, "test-key-for-password-reset-only-1234", mailer)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(reset.codeDigest("one@example.com", "012345"), reset.codeDigest("two@example.com", "012345")) {
		t.Fatal("a reset code must be bound to its email")
	}
}

func TestResetEmailIncludesCodeAndLink(t *testing.T) {
	for _, tc := range []struct{ origin, want string }{
		{"", "https://pochta-premium.tech/auth/reset-password"},
		{"https://localhost:8443/", "https://localhost:8443/auth/reset-password"},
	} {
		mailer, err := NewResetMailer("smtp.example.com:587", "fixture", "fixture", "account@example.com", tc.origin)
		if err != nil {
			t.Fatal(err)
		}
		message := resetEmail(mailer.from, "recipient@example.com", "000123", mailer.resetURL)
		_, encodedBody, ok := bytes.Cut(message, []byte("\r\n\r\n"))
		if !ok {
			t.Fatal("missing email body")
		}
		body, err := io.ReadAll(quotedprintable.NewReader(bytes.NewReader(encodedBody)))
		if err != nil || !bytes.Contains(body, []byte("000123")) ||
			!bytes.Contains(body, []byte("\r\n"+tc.want+"#code=000123&email=recipient%40example.com\r\n")) {
			t.Fatalf("invalid password reset email body: %q, %v", body, err)
		}
	}
	for _, origin := range []string{"http://example.com", "https://example.com/page", "https://example.com?code=000123", "https://user@example.com"} {
		if _, err := NewResetMailer("smtp.example.com:587", "fixture", "fixture", "account@example.com", origin); err == nil {
			t.Errorf("accepted invalid origin %q", origin)
		}
	}
}

func TestPasswordResetSkipsDemoAddress(t *testing.T) {
	reset := &PasswordReset{}
	// Reserved addresses must not require database or SMTP access.
	if err := reset.issue(t.Context(), "demo@example.invalid"); err != nil {
		t.Fatal(err)
	}
}
