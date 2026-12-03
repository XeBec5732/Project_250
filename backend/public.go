package main

import (
	"net/http"
	"strconv"
	"time"
)

// These handlers give data for the public pages. Anyone can call them.

type Teacher struct {
	ID            int    `json:"id"`
	Name          string `json:"name"`
	Designation   string `json:"designation"`
	Subject       string `json:"subject"`
	Qualification string `json:"qualification"`
}

type Activity struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	Category    string `json:"category"`
	Description string `json:"description"`
	Schedule    string `json:"schedule"`
}

type Notice struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	Important bool      `json:"important"`
	CreatedAt time.Time `json:"created_at"`
}

func listTeachers(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id, name, designation, subject, qualification FROM teachers ORDER BY id")
	if err != nil {
		sendError(w, 500, "Database error")
		return
	}
	defer rows.Close()

	teachers := []Teacher{}
	for rows.Next() {
		var t Teacher
		rows.Scan(&t.ID, &t.Name, &t.Designation, &t.Subject, &t.Qualification)
		teachers = append(teachers, t)
	}
	sendJSON(w, 200, teachers)
}

func listActivities(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id, title, category, description, schedule FROM activities ORDER BY id")
	if err != nil {
		sendError(w, 500, "Database error")
		return
	}
	defer rows.Close()

	activities := []Activity{}
	for rows.Next() {
		var a Activity
		rows.Scan(&a.ID, &a.Title, &a.Category, &a.Description, &a.Schedule)
		activities = append(activities, a)
	}
	sendJSON(w, 200, activities)
}

// listNotices returns the newest notices first. /api/notices?limit=3 gives only 3.
func listNotices(w http.ResponseWriter, r *http.Request) {
	limit, err := strconv.Atoi(r.URL.Query().Get("limit"))
	if err != nil || limit <= 0 {
		limit = 100
	}

	rows, err := db.Query("SELECT id, title, body, important, created_at FROM notices ORDER BY created_at DESC LIMIT $1", limit)
	if err != nil {
		sendError(w, 500, "Database error")
		return
	}
	defer rows.Close()

	notices := []Notice{}
	for rows.Next() {
		var n Notice
		rows.Scan(&n.ID, &n.Title, &n.Body, &n.Important, &n.CreatedAt)
		notices = append(notices, n)
	}
	sendJSON(w, 200, notices)
}
