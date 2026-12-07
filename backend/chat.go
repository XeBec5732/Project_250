package main

import (
	"net/http"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// ---------- Public chat on the home page ----------
// Anyone can post, everyone can read, and the admin answers under each message.

type ChatMessage struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Message   string `json:"message"`
	Reply     string `json:"reply"`
	RepliedAt string `json:"replied_at"`
	CreatedAt string `json:"created_at"`
}

func listChat(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query(`SELECT id, name, message, reply, replied_at, created_at FROM
		(SELECT * FROM chat ORDER BY id DESC LIMIT 100) ORDER BY id`)
	if err != nil {
		sendError(w, 500, "Database error")
		return
	}
	defer rows.Close()
	list := []ChatMessage{}
	for rows.Next() {
		var m ChatMessage
		rows.Scan(&m.ID, &m.Name, &m.Message, &m.Reply, &m.RepliedAt, &m.CreatedAt)
		list = append(list, m)
	}
	sendJSON(w, 200, list)
}

// a very small spam guard: one message every 5 seconds from the same address
var (
	lastPost   = map[string]time.Time{}
	lastPostMu sync.Mutex
)

func tooFast(r *http.Request) bool {
	ip := r.RemoteAddr
	if i := strings.LastIndex(ip, ":"); i > 0 {
		ip = ip[:i]
	}
	lastPostMu.Lock()
	defer lastPostMu.Unlock()
	now := time.Now()
	if now.Sub(lastPost[ip]) < 5*time.Second {
		return true
	}
	if len(lastPost) > 5000 {
		lastPost = map[string]time.Time{}
	}
	lastPost[ip] = now
	return false
}

func addChat(w http.ResponseWriter, r *http.Request) {
	var f struct{ Name, Message string }
	if readJSON(r, &f) != nil {
		sendError(w, 400, "Invalid request")
		return
	}
	f.Name, f.Message = strings.TrimSpace(f.Name), strings.TrimSpace(f.Message)
	if f.Name == "" || f.Message == "" {
		sendError(w, 400, "Please write your name and a message")
		return
	}
	if utf8.RuneCountInString(f.Name) > 40 || utf8.RuneCountInString(f.Message) > 500 {
		sendError(w, 400, "Name can be 40 letters and the message 500 letters at most")
		return
	}
	if hasBlockedWord(f.Name) || hasBlockedWord(f.Message) {
		sendError(w, 400, "Your message was not sent because it uses a word that is not allowed. Please be kind.")
		return
	}
	if tooFast(r) {
		sendError(w, 429, "Please wait a few seconds before sending again")
		return
	}
	res, err := db.Exec("INSERT INTO chat (name, message) VALUES (?, ?)", f.Name, f.Message)
	if err != nil {
		sendError(w, 500, "Database error")
		return
	}
	id, _ := res.LastInsertId()
	sendJSON(w, 201, map[string]any{"id": id})
}

func replyChat(w http.ResponseWriter, r *http.Request) {
	var f struct{ Reply string }
	if readJSON(r, &f) != nil {
		sendError(w, 400, "Invalid request")
		return
	}
	f.Reply = strings.TrimSpace(f.Reply)
	res, _ := db.Exec("UPDATE chat SET reply = ?, replied_at = CASE WHEN ? = '' THEN '' ELSE datetime('now') END WHERE id = ?",
		f.Reply, f.Reply, r.PathValue("id"))
	if n, _ := res.RowsAffected(); n == 0 {
		sendError(w, 404, "Message not found")
		return
	}
	sendJSON(w, 200, map[string]bool{"ok": true})
}

func deleteChat(w http.ResponseWriter, r *http.Request) {
	db.Exec("DELETE FROM chat WHERE id = ?", r.PathValue("id"))
	sendJSON(w, 200, map[string]bool{"ok": true})
}

// ---------- Private message to the admin, answered by email ----------

func replyMessage(w http.ResponseWriter, r *http.Request) {
	var f struct{ Reply string }
	if readJSON(r, &f) != nil || strings.TrimSpace(f.Reply) == "" {
		sendError(w, 400, "Please write a reply")
		return
	}
	var name, email, subject, message string
	err := db.QueryRow("SELECT name, email, subject, message FROM messages WHERE id = ?", r.PathValue("id")).
		Scan(&name, &email, &subject, &message)
	if err != nil {
		sendError(w, 404, "Message not found")
		return
	}
	reply := strings.TrimSpace(f.Reply)
	db.Exec("UPDATE messages SET reply = ?, replied_at = datetime('now') WHERE id = ?", reply, r.PathValue("id"))

	mailSubject, body := replyMail(name, subject, message, reply)
	err = sendMail(email, mailSubject, body)
	logMailError(err)
	switch {
	case err == nil:
		sendJSON(w, 200, map[string]any{"emailed": true, "message": "Reply sent to " + email})
	case err == errMailOff:
		sendJSON(w, 200, map[string]any{"emailed": false, "message": "Reply saved, but email is not set up yet (add SMTP settings to .env)"})
	default:
		sendJSON(w, 200, map[string]any{"emailed": false, "message": "Reply saved, but the email could not be sent: " + err.Error()})
	}
}
