package main

import (
	"database/sql"
	"net/http"
	"regexp"
	"strings"
	"time"
)

// rowsToList turns SQL rows into a list of maps so we can send them as JSON.
// This saves us from writing a struct for every table.
func rowsToList(rows *sql.Rows) []map[string]any {
	defer rows.Close()
	columns, _ := rows.Columns()
	list := []map[string]any{}
	for rows.Next() {
		values := make([]any, len(columns))
		pointers := make([]any, len(columns))
		for i := range values {
			pointers[i] = &values[i]
		}
		rows.Scan(pointers...)
		item := map[string]any{}
		for i, col := range columns {
			if t, ok := values[i].(time.Time); ok {
				item[col] = t.Format("2006-01-02")
			} else {
				item[col] = values[i]
			}
		}
		list = append(list, item)
	}
	return list
}

// queryList runs a SELECT and sends the result as JSON
func queryList(w http.ResponseWriter, query string, args ...any) {
	rows, err := db.Query(query, args...)
	if err != nil {
		sendError(w, 500, err.Error())
		return
	}
	sendJSON(w, 200, rowsToList(rows))
}

func getSchool(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT * FROM school_info WHERE id = 1")
	if err != nil {
		sendError(w, 500, err.Error())
		return
	}
	list := rowsToList(rows)
	if len(list) == 0 {
		sendError(w, 404, "School info not found")
		return
	}
	sendJSON(w, 200, list[0])
}

// GET /api/teachers?search=rahim&subject=English
func getTeachers(w http.ResponseWriter, r *http.Request) {
	search := "%" + r.URL.Query().Get("search") + "%"
	subject := r.URL.Query().Get("subject")
	queryList(w, `SELECT id, name, designation, subject, qualification, photo FROM teachers
		WHERE name ILIKE $1 AND ($2 = '' OR subject = $2) ORDER BY id`, search, subject)
}

func getStaff(w http.ResponseWriter, r *http.Request) {
	queryList(w, "SELECT * FROM staff ORDER BY id")
}

// GET /api/notices?search=exam&category=holiday
func getNotices(w http.ResponseWriter, r *http.Request) {
	search := "%" + r.URL.Query().Get("search") + "%"
	category := r.URL.Query().Get("category")
	queryList(w, `SELECT * FROM notices
		WHERE (title ILIKE $1 OR description ILIKE $1) AND ($2 = '' OR category = $2)
		ORDER BY important DESC, created_at DESC`, search, category)
}

// GET /api/events?type=sports
func getEvents(w http.ResponseWriter, r *http.Request) {
	queryList(w, "SELECT * FROM events WHERE ($1 = '' OR type = $1) ORDER BY event_date DESC",
		r.URL.Query().Get("type"))
}

// GET /api/achievements?category=sports - student achievements with the student's name
func getAchievements(w http.ResponseWriter, r *http.Request) {
	queryList(w, `SELECT a.id, a.title, a.category, a.year, s.name AS student_name, s.class
		FROM achievements a JOIN students s ON s.id = a.student_id
		WHERE ($1 = '' OR a.category = $1) ORDER BY a.year DESC, a.id DESC`, r.URL.Query().Get("category"))
}

func getGallery(w http.ResponseWriter, r *http.Request) {
	queryList(w, "SELECT * FROM gallery ORDER BY id")
}

func getAlumni(w http.ResponseWriter, r *http.Request) {
	queryList(w, "SELECT * FROM alumni ORDER BY id")
}

// GET /api/stats - numbers for the homepage (no personal data)
func getStats(w http.ResponseWriter, r *http.Request) {
	var students, teachers, alumni int
	db.QueryRow("SELECT COUNT(*) FROM students").Scan(&students)
	db.QueryRow("SELECT COUNT(*) FROM teachers").Scan(&teachers)
	db.QueryRow("SELECT COUNT(*) FROM alumni").Scan(&alumni)

	rows, _ := db.Query("SELECT class, COUNT(*) AS students FROM students GROUP BY class ORDER BY class")
	sendJSON(w, 200, map[string]any{
		"students": students, "teachers": teachers, "alumni": alumni, "classes": rowsToList(rows),
	})
}

var phonePattern = regexp.MustCompile(`^01[3-9][0-9]{8}$`) // Bangladeshi mobile number

// POST /api/admissions - the admission inquiry form
func addAdmission(w http.ResponseWriter, r *http.Request) {
	var a struct {
		ApplicantName  string `json:"applicant_name"`
		Class          string `json:"class"`
		GuardianName   string `json:"guardian_name"`
		GuardianPhone  string `json:"guardian_phone"`
		Email          string `json:"email"`
		PreviousSchool string `json:"previous_school"`
		Message        string `json:"message"`
	}
	if err := readJSON(r, &a); err != nil {
		sendError(w, 400, "Invalid form data")
		return
	}
	a.GuardianPhone = strings.ReplaceAll(a.GuardianPhone, " ", "")

	// check the form on the server too (never trust only the browser)
	if len(strings.TrimSpace(a.ApplicantName)) < 3 || len(strings.TrimSpace(a.GuardianName)) < 3 {
		sendError(w, 400, "Please write the full names")
		return
	}
	if a.Class == "" {
		sendError(w, 400, "Please select a class")
		return
	}
	if !phonePattern.MatchString(a.GuardianPhone) {
		sendError(w, 400, "Phone number must look like 01712345678")
		return
	}

	_, err := db.Exec(`INSERT INTO admissions (applicant_name, class, guardian_name, guardian_phone, email, previous_school, message)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		a.ApplicantName, a.Class, a.GuardianName, a.GuardianPhone, a.Email, a.PreviousSchool, a.Message)
	if err != nil {
		sendError(w, 500, "Could not save the form")
		return
	}
	sendJSON(w, 201, map[string]string{"message": "Thank you! The school office will contact you."})
}

// POST /api/visit - visitor counter.
// We count a visit only if the browser does not have the "visited" cookie.
// The cookie lasts 30 minutes, so refreshing the page does not increase the count.
func countVisit(w http.ResponseWriter, r *http.Request) {
	if _, err := r.Cookie("visited"); err != nil {
		db.Exec("INSERT INTO visits DEFAULT VALUES")
		http.SetCookie(w, &http.Cookie{Name: "visited", Value: "yes", Path: "/", MaxAge: 30 * 60})
	}
	var total int
	db.QueryRow("SELECT COUNT(*) FROM visits").Scan(&total)
	sendJSON(w, 200, map[string]int{"total": total})
}
