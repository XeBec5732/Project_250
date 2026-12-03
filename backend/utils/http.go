// Package utils holds small helpers shared by handlers and services.
package utils

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"strings"
)

// APIError is returned as {"error": "...", "fields": {...}}.
type APIError struct {
	Status  int               `json:"-"`
	Message string            `json:"error"`
	Fields  map[string]string `json:"fields,omitempty"`
}

func (e *APIError) Error() string { return e.Message }

func NewError(status int, msg string) *APIError { return &APIError{Status: status, Message: msg} }

func ValidationError(fields map[string]string) *APIError {
	return &APIError{Status: http.StatusUnprocessableEntity, Message: "Please correct the highlighted fields.", Fields: fields}
}

var (
	ErrNotFound     = NewError(http.StatusNotFound, "Not found.")
	ErrUnauthorized = NewError(http.StatusUnauthorized, "Please log in.")
	ErrForbidden    = NewError(http.StatusForbidden, "You do not have permission to do this.")
)

func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("write json", "error", err)
	}
}

// WriteError converts any error into a JSON error response. Unknown errors are
// logged and returned as a generic 500 so internal details never leak.
func WriteError(w http.ResponseWriter, err error) {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		WriteJSON(w, apiErr.Status, apiErr)
		return
	}
	slog.Error("internal error", "error", err)
	WriteJSON(w, http.StatusInternalServerError, &APIError{Message: "Something went wrong. Please try again."})
}

// DecodeJSON reads a JSON body of at most 1 MB into dst.
func DecodeJSON(r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(nil, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.UseNumber()
	if err := dec.Decode(dst); err != nil {
		if errors.Is(err, io.EOF) {
			return NewError(http.StatusBadRequest, "Request body is empty.")
		}
		return NewError(http.StatusBadRequest, "Invalid JSON: "+err.Error())
	}
	return nil
}

// PathID parses the {id} path value as a positive integer.
func PathID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, NewError(http.StatusBadRequest, "Invalid id.")
	}
	return id, nil
}

// Pagination reads ?page=&limit= with sane bounds.
func Pagination(r *http.Request, defLimit, maxLimit int) (limit, offset, page int) {
	q := r.URL.Query()
	page, _ = strconv.Atoi(q.Get("page"))
	if page < 1 {
		page = 1
	}
	limit, _ = strconv.Atoi(q.Get("limit"))
	if limit < 1 {
		limit = defLimit
	}
	if limit > maxLimit {
		limit = maxLimit
	}
	return limit, (page - 1) * limit, page
}

// ClientIP returns the remote IP, honouring X-Forwarded-For only behind a trusted proxy.
func ClientIP(r *http.Request, trustProxy bool) string {
	if trustProxy {
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			return strings.TrimSpace(strings.Split(xff, ",")[0])
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// HashString returns hex SHA-256 — used so raw IPs and session tokens are never stored.
func HashString(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

// RandomToken returns n random bytes as hex.
func RandomToken(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

// NewUUID returns a random RFC 4122 version-4 UUID string.
func NewUUID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}
