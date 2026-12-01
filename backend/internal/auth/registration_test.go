package auth

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestPasswordHash(t *testing.T) {
	const password = "example пароль"
	first, err := hashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	second, err := hashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	if first == second || !verifyPassword(password, first) || verifyPassword("incorrect password", first) {
		t.Fatal("password hash did not authenticate as expected")
	}
	if verifyPassword(password, strings.Replace(first, "m=19456", "m=99999", 1)) ||
		verifyPassword(password, first+"A") {
		t.Fatal("malformed password hash was accepted")
	}
}

type registrationStoreFunc func(context.Context, string, string, string) (int64, error)

func (f registrationStoreFunc) createCustomer(ctx context.Context, email, hash, version string) (int64, error) {
	return f(ctx, email, hash, version)
}

func TestRegister(t *testing.T) {
	input := Registration{
		Email: " Customer@Example.com ", Password: "example пароль",
		PersonalDataConsent: true, ConsentVersion: RegistrationConsentVersion,
	}
	for _, tt := range []struct {
		name   string
		change func(*Registration)
		want   error
	}{
		{"valid", func(*Registration) {}, nil},
		{"invalid email", func(r *Registration) { r.Email = "Test <customer@example.com>" }, ErrInvalidEmail},
		{"missing consent", func(r *Registration) { r.PersonalDataConsent = false }, ErrConsentRequired},
		{"stale consent", func(r *Registration) { r.ConsentVersion = "obsolete" }, ErrConsentRequired},
		{"short password", func(r *Registration) { r.Password = "short" }, ErrInvalidPassword},
		{"large password", func(r *Registration) { r.Password = strings.Repeat("a", 257) }, ErrInvalidPassword},
	} {
		t.Run(tt.name, func(t *testing.T) {
			value := input
			tt.change(&value)
			service := Service{repository: registrationStoreFunc(func(ctx context.Context, email, hash, version string) (int64, error) {
				if tt.want != nil {
					t.Fatal("invalid input reached the repository")
				}
				if _, ok := ctx.Deadline(); !ok || email != "customer@example.com" ||
					version != RegistrationConsentVersion || !verifyPassword(input.Password, hash) {
					t.Fatal("repository received incorrect registration data")
				}
				return 1, nil
			})}
			id, err := service.Register(t.Context(), value)
			if !errors.Is(err, tt.want) || (tt.want == nil && id != 1) {
				t.Fatalf("Register returned id=%d, error=%v, expected error=%v", id, err, tt.want)
			}
		})
	}
}

func TestBlockedPasswordsApplyOnlyToNewCredentials(t *testing.T) {
	for _, password := range []string{"Password123456", "123456789012"} {
		if !validPassword(password) || validNewPassword(password) {
			t.Fatal("blocklist must apply only when setting a password")
		}
	}
}
