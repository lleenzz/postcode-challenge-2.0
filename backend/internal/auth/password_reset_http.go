package auth

import (
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
)

func registerPasswordResetRoutes(r chi.Router, reset *PasswordReset) {
	protect := (&authHandler{}).protect
	var requestLimits, confirmLimits limiter
	r.With(protect).Post("/password-reset/request", func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Email string `json:"email"`
		}
		if !readAuthBody(w, r, &input) || !allowAuthAttempt(w, r, &requestLimits, input.Email) {
			return
		}
		email := strings.ToLower(strings.TrimSpace(input.Email))
		if len(email) > 254 || !isEmail(email) {
			fail(w, http.StatusBadRequest, "invalid_email", "Invalid email address")
			return
		}
		if reset == nil {
			resetUnavailable(w)
			return
		}
		select {
		case reset.queue <- email:
			w.WriteHeader(http.StatusAccepted)
		default:
			w.Header().Set("Retry-After", "60")
			resetUnavailable(w)
		}
	})
	r.With(protect, limitPasswordWork).Post("/password-reset/confirm", func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Email    string `json:"email"`
			Code     string `json:"code"`
			Password string `json:"password"`
		}
		if !readAuthBody(w, r, &input) || !allowAuthAttempt(w, r, &confirmLimits, input.Email) {
			return
		}
		email := strings.ToLower(strings.TrimSpace(input.Email))
		if len(email) > 254 || !isEmail(email) || !validResetCode(input.Code) {
			fail(w, http.StatusBadRequest, "invalid_reset_code", "Invalid or expired code")
			return
		}
		if !validNewPassword(input.Password) {
			fail(w, http.StatusBadRequest, "invalid_password", "Invalid new password")
			return
		}
		if reset == nil {
			resetUnavailable(w)
			return
		}
		err := reset.confirm(r.Context(), email, input.Code, input.Password)
		switch {
		case err == nil:
			w.WriteHeader(http.StatusNoContent)
		case errors.Is(err, errInvalidResetCode):
			fail(w, http.StatusBadRequest, "invalid_reset_code", "Invalid or expired code")
		default:
			internalError(w)
		}
	})
}

func resetUnavailable(w http.ResponseWriter) {
	fail(w, http.StatusServiceUnavailable, "reset_unavailable", "Password reset is temporarily unavailable")
}
