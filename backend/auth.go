package main

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// Which table and column to check for each type of login
var loginTables = map[string]string{
	"admin":   "SELECT id, password_hash FROM admins WHERE username = $1",
	"teacher": "SELECT id, password_hash FROM teachers WHERE username = $1",
	"student": "SELECT id, password_hash FROM students WHERE UPPER(student_code) = UPPER($1)",
}

func hashPassword(password string) string {
	hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hash)
}

func checkPassword(hash, password string) bool {
	return hash != "" && bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// POST /api/login   body: {"role": "student", "username": "S202607A05", "password": "..."}
func login(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Role     string `json:"role"`
		Username string `json:"username"`
		Password string `json:"password"`
	}
	readJSON(r, &body)

	query, ok := loginTables[body.Role]
	if !ok {
		sendError(w, 400, "Unknown login type")
		return
	}

	var id int
	var hash string
	err := db.QueryRow(query, strings.TrimSpace(body.Username)).Scan(&id, &hash)
	if err != nil || !checkPassword(hash, body.Password) {
		sendError(w, 401, "Wrong username or password")
		return
	}

	// make a random token, save it in the sessions table and give it to the browser as a cookie
	bytes := make([]byte, 32)
	rand.Read(bytes)
	token := hex.EncodeToString(bytes)
	db.Exec("INSERT INTO sessions (token, role, user_id, expires_at) VALUES ($1, $2, $3, $4)",
		token, body.Role, id, time.Now().Add(12*time.Hour))

	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    token,
		Path:     "/",
		HttpOnly: true,                    // JavaScript cannot read it
		SameSite: http.SameSiteStrictMode, // not sent from other websites
		MaxAge:   12 * 60 * 60,
	})
	sendJSON(w, 200, map[string]any{"role": body.Role, "id": id})
}

func logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie("session"); err == nil {
		db.Exec("DELETE FROM sessions WHERE token = $1", cookie.Value)
	}
	http.SetCookie(w, &http.Cookie{Name: "session", Value: "", Path: "/", MaxAge: -1})
	sendJSON(w, 200, map[string]string{"message": "Logged out"})
}

// currentUser finds who is logged in from the session cookie
func currentUser(r *http.Request) (role string, id int) {
	cookie, err := r.Cookie("session")
	if err != nil {
		return "", 0
	}
	db.QueryRow("SELECT role, user_id FROM sessions WHERE token = $1 AND expires_at > NOW()",
		cookie.Value).Scan(&role, &id)
	return role, id
}

// only() protects a handler so that just one type of user can use it.
// The handler also gets the logged in user's id.
func only(role string, handler func(http.ResponseWriter, *http.Request, int)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userRole, userID := currentUser(r)
		if userRole != role {
			sendError(w, 401, "Please log in as "+role)
			return
		}
		handler(w, r, userID)
	}
}

// GET /api/me - tells the page who is logged in
func me(w http.ResponseWriter, r *http.Request) {
	role, id := currentUser(r)
	if role == "" {
		sendError(w, 401, "Not logged in")
		return
	}
	var name string
	switch role {
	case "admin":
		db.QueryRow("SELECT username FROM admins WHERE id = $1", id).Scan(&name)
	case "teacher":
		db.QueryRow("SELECT name FROM teachers WHERE id = $1", id).Scan(&name)
	case "student":
		db.QueryRow("SELECT name FROM students WHERE id = $1", id).Scan(&name)
	}
	sendJSON(w, 200, map[string]any{"role": role, "id": id, "name": name})
}

// PUT /api/password - any logged in user can change their own password
func changePassword(w http.ResponseWriter, r *http.Request) {
	role, id := currentUser(r)
	if role == "" {
		sendError(w, 401, "Not logged in")
		return
	}
	var body struct {
		Old string `json:"old_password"`
		New string `json:"new_password"`
	}
	readJSON(r, &body)

	table := map[string]string{"admin": "admins", "teacher": "teachers", "student": "students"}[role]
	var hash string
	db.QueryRow("SELECT password_hash FROM "+table+" WHERE id = $1", id).Scan(&hash)
	if !checkPassword(hash, body.Old) {
		sendError(w, 400, "Old password is wrong")
		return
	}
	if len(body.New) < 6 {
		sendError(w, 400, "New password must be at least 6 characters")
		return
	}
	db.Exec("UPDATE "+table+" SET password_hash = $1 WHERE id = $2", hashPassword(body.New), id)
	sendJSON(w, 200, map[string]string{"message": "Password changed"})
}
