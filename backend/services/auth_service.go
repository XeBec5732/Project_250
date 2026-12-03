package services

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/stjoseph-khulna/school-website/backend/models"
	"github.com/stjoseph-khulna/school-website/backend/repositories"
	"github.com/stjoseph-khulna/school-website/backend/utils"
)

const bcryptCost = 12

var usernameRe = regexp.MustCompile(`^[a-zA-Z0-9_.-]{3,50}$`)

type AuthService struct {
	Admins     *repositories.AdminRepo
	SessionTTL time.Duration
}

// a valid hash of a random string, used to equalise timing when a username does not exist
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("not-a-real-password"), bcryptCost)

func HashPassword(pw string) (string, error) {
	h, err := bcrypt.GenerateFromPassword([]byte(pw), bcryptCost)
	return string(h), err
}

func ValidatePassword(pw string) string {
	if len(pw) < 8 {
		return "Password must be at least 8 characters."
	}
	if len(pw) > 72 { // bcrypt limit
		return "Password must be at most 72 characters."
	}
	return ""
}

var errBadLogin = utils.NewError(http.StatusUnauthorized, "Incorrect username or password.")

// Login checks credentials and creates a server-side session. It returns the
// raw token (sent to the browser in an HttpOnly cookie); only its SHA-256 is stored.
func (s *AuthService) Login(ctx context.Context, username, password, ip, ua string) (string, *models.Admin, error) {
	username = strings.TrimSpace(username)
	if username == "" || password == "" {
		return "", nil, errBadLogin
	}
	admin, err := s.Admins.GetByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, utils.ErrNotFound) {
			bcrypt.CompareHashAndPassword(dummyHash, []byte(password)) // constant-ish time
			return "", nil, errBadLogin
		}
		return "", nil, err
	}
	if bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(password)) != nil || !admin.IsActive {
		return "", nil, errBadLogin
	}
	token := utils.RandomToken(32)
	if len(ua) > 300 {
		ua = ua[:300]
	}
	if err := s.Admins.CreateSession(ctx, admin.ID, utils.HashString(token), utils.HashString(ip), ua, time.Now().Add(s.SessionTTL)); err != nil {
		return "", nil, err
	}
	return token, admin, nil
}

func (s *AuthService) Authenticate(ctx context.Context, token string) (*models.Admin, error) {
	if len(token) != 64 {
		return nil, utils.ErrUnauthorized
	}
	a, err := s.Admins.AdminBySession(ctx, utils.HashString(token))
	if errors.Is(err, utils.ErrNotFound) {
		return nil, utils.ErrUnauthorized
	}
	return a, err
}

func (s *AuthService) Logout(ctx context.Context, token string) error {
	return s.Admins.DeleteSession(ctx, utils.HashString(token))
}

func (s *AuthService) CreateAdmin(ctx context.Context, username, fullName, password, role string) (int64, error) {
	errs := map[string]string{}
	username = strings.TrimSpace(username)
	fullName = utils.Clean(fullName)
	if !usernameRe.MatchString(username) {
		errs["username"] = "3–50 characters: letters, digits, _ . -"
	}
	if msg := ValidatePassword(password); msg != "" {
		errs["password"] = msg
	}
	if role != "superadmin" && role != "editor" {
		errs["role"] = "Role must be superadmin or editor."
	}
	if utils.TooLong(fullName, 120) {
		errs["full_name"] = "Too long."
	}
	if len(errs) > 0 {
		return 0, utils.ValidationError(errs)
	}
	hash, err := HashPassword(password)
	if err != nil {
		return 0, err
	}
	return s.Admins.Create(ctx, username, fullName, hash, role)
}

func (s *AuthService) ChangePassword(ctx context.Context, admin *models.Admin, current, next string) error {
	if bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(current)) != nil {
		return utils.ValidationError(map[string]string{"current_password": "Current password is incorrect."})
	}
	if msg := ValidatePassword(next); msg != "" {
		return utils.ValidationError(map[string]string{"new_password": msg})
	}
	hash, err := HashPassword(next)
	if err != nil {
		return err
	}
	return s.Admins.UpdatePassword(ctx, admin.ID, hash)
}

// EnsureInitialAdmin creates the first superadmin from environment variables
// when the admins table is empty.
func (s *AuthService) EnsureInitialAdmin(ctx context.Context, username, password, fullName string) error {
	n, err := s.Admins.Count(ctx)
	if err != nil || n > 0 {
		return err
	}
	if password == "" {
		return errors.New("no admin exists yet: set ADMIN_PASSWORD (min 8 chars) in the environment")
	}
	if _, err := s.CreateAdmin(ctx, username, fullName, password, "superadmin"); err != nil {
		return err
	}
	slog.Info("created initial superadmin", "username", username)
	return nil
}

// StartSessionCleanup removes expired sessions every hour.
func (s *AuthService) StartSessionCleanup(ctx context.Context) {
	go func() {
		t := time.NewTicker(time.Hour)
		defer t.Stop()
		for {
			if n, err := s.Admins.DeleteExpiredSessions(ctx); err == nil && n > 0 {
				slog.Info("removed expired sessions", "count", n)
			}
			select {
			case <-ctx.Done():
				return
			case <-t.C:
			}
		}
	}()
}
