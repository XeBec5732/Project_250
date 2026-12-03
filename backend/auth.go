package main

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"net/http"
	"strings"
)

// ---------- Passwords ----------
// We never save the real password. We save "salt:hash".
// The salt is random, so two students with the same password get different hashes.

func hashPassword(password string) string {
	salt := make([]byte, 16)
	rand.Read(salt)
	key, _ := pbkdf2.Key(sha256.New, password, salt, 100000, 32)
	return hex.EncodeToString(salt) + ":" + hex.EncodeToString(key)
}

func checkPassword(password, saved string) bool {
	parts := strings.Split(saved, ":")
	if len(parts) != 2 {
		return false
	}
	salt, err := hex.DecodeString(parts[0])
	if err != nil {
		return false
	}
	key, _ := pbkdf2.Key(sha256.New, password, salt, 100000, 32)
	return subtle.ConstantTimeCompare([]byte(hex.EncodeToString(key)), []byte(parts[1])) == 1
}

// ---------- Login / logout ----------

type loginForm struct {
	Role     string `json:"role"` // "student" or "admin"
	Username string `json:"username"`
	Password string `json:"password"`
}

func login(w http.ResponseWriter, r *http.Request) {
	var form loginForm
	if readJSON(r, &form) != nil {
		sendError(w, 400, "Invalid request")
		return
	}

	form.Username = strings.TrimSpace(form.Username)

	var id int
	var hash string
	var err error

	switch form.Role {
	case "student":
		err = db.QueryRow("SELECT id, password_hash FROM students WHERE student_id = $1", form.Username).Scan(&id, &hash)
	case "admin":
		err = db.QueryRow("SELECT id, password_hash FROM admins WHERE username = $1", form.Username).Scan(&id, &hash)
	default:
		sendError(w, 400, "Unknown role")
		return
	}

	if err != nil || !checkPassword(form.Password, hash) {
		sendError(w, 401, "Wrong ID or password")
		return
	}

	// Make a random token, save it in the database and in a browser cookie
	tokenBytes := make([]byte, 32)
	rand.Read(tokenBytes)
	token := hex.EncodeToString(tokenBytes)

	_, err = db.Exec("INSERT INTO sessions (token, role, user_id, expires_at) VALUES ($1, $2, $3, NOW() + INTERVAL '1 day')",
		token, form.Role, id)
	if err != nil {
		sendError(w, 500, "Could not log in")
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    token,
		Path:     "/",
		MaxAge:   86400, // 1 day
		HttpOnly: true,  // JavaScript cannot read it
		SameSite: http.SameSiteLaxMode,
	})
	sendJSON(w, 200, map[string]string{"role": form.Role})
}

func logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie("session"); err == nil {
		db.Exec("DELETE FROM sessions WHERE token = $1", cookie.Value)
	}
	http.SetCookie(w, &http.Cookie{Name: "session", Value: "", Path: "/", MaxAge: -1})
	sendJSON(w, 200, map[string]string{"message": "Logged out"})
}

// ---------- Protecting pages ----------

// protectedHandler is a handler that also gets the id of the logged-in user
type protectedHandler func(w http.ResponseWriter, r *http.Request, userID int)

// onlyFor checks the session cookie. If the user is not logged in with the
// right role, it stops the request. Otherwise it runs the real handler.
func onlyFor(role string, next protectedHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session")
		if err != nil {
			sendError(w, 401, "Please log in")
			return
		}

		var savedRole string
		var userID int
		err = db.QueryRow("SELECT role, user_id FROM sessions WHERE token = $1 AND expires_at > NOW()",
			cookie.Value).Scan(&savedRole, &userID)
		if err != nil || savedRole != role {
			sendError(w, 401, "Please log in")
			return
		}

		next(w, r, userID)
	}
}
