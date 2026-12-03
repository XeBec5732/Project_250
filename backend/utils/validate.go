package utils

import (
	"database/sql"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"
)

var (
	emailRe = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]{2,}$`)
	// Bangladeshi mobile: 01XXXXXXXXX, optionally prefixed with +88 / 88
	bdPhoneRe = regexp.MustCompile(`^(?:\+?88)?01[3-9]\d{8}$`)
	uuidRe    = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
)

func IsEmail(s string) bool { return len(s) <= 120 && emailRe.MatchString(s) }

func IsUUID(s string) bool { return uuidRe.MatchString(s) }

// NormalizePhone strips spaces/dashes and validates a Bangladeshi mobile number.
func NormalizePhone(s string) (string, bool) {
	s = strings.NewReplacer(" ", "", "-", "", "(", "", ")", "").Replace(s)
	return s, bdPhoneRe.MatchString(s)
}

// Clean trims whitespace and removes control characters (except newlines/tabs).
func Clean(s string) string {
	s = strings.TrimSpace(s)
	return strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' || r >= 32 && r != 127 {
			return r
		}
		return -1
	}, s)
}

func TooLong(s string, max int) bool { return utf8.RuneCountInString(s) > max }

// IsSafeURL accepts site-relative paths (/uploads/..., /assets/...) or http(s) URLs.
// It rejects javascript:, data: and other schemes that could be abused.
func IsSafeURL(s string) bool {
	if s == "" {
		return true
	}
	if strings.HasPrefix(s, "/") && !strings.HasPrefix(s, "//") {
		return !strings.ContainsAny(s, "\"'<> ")
	}
	u, err := url.Parse(s)
	if err != nil {
		return false
	}
	return (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

// SQLState lets us inspect PostgreSQL error codes without importing driver internals.
// (pgconn.PgError implements SQLState() string.)
type sqlStater interface{ SQLState() string }

// TranslateDBError maps well-known PostgreSQL errors to friendly API errors.
func TranslateDBError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	var s sqlStater
	if errors.As(err, &s) {
		switch s.SQLState() {
		case "23505":
			return NewError(http.StatusConflict, "A record with the same unique value already exists.")
		case "23503":
			return NewError(http.StatusBadRequest, "A linked record does not exist (or is still in use).")
		case "23514", "22P02", "22007", "22008":
			return NewError(http.StatusBadRequest, "One of the values is not allowed.")
		}
	}
	return err
}
