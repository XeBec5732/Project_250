package main

import (
	"net/http"
	"strconv"
	"strings"
)

// All handlers in this file are only for the admin (see onlyFor in auth.go).

// adminStats gives the numbers shown on the admin dashboard
func adminStats(w http.ResponseWriter, r *http.Request, userID int) {
	stats := map[string]int{}
	for _, table := range []string{"students", "teachers", "notices", "activities"} {
		var count int
		db.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&count)
		stats[table] = count
	}
	sendJSON(w, 200, stats)
}

// ---------- Students ----------

func adminListStudents(w http.ResponseWriter, r *http.Request, userID int) {
	rows, err := db.Query("SELECT id, student_id, name, class, section, roll, guardian, phone FROM students ORDER BY class DESC, section, roll")
	if err != nil {
		sendError(w, 500, "Database error")
		return
	}
	defer rows.Close()

	students := []Student{}
	for rows.Next() {
		var s Student
		rows.Scan(&s.ID, &s.StudentID, &s.Name, &s.Class, &s.Section, &s.Roll, &s.Guardian, &s.Phone)
		students = append(students, s)
	}
	sendJSON(w, 200, students)
}

type newStudent struct {
	Student
	Password string `json:"password"`
}

func adminAddStudent(w http.ResponseWriter, r *http.Request, userID int) {
	var s newStudent
	if readJSON(r, &s) != nil || s.StudentID == "" || s.Name == "" {
		sendError(w, 400, "Student ID and name are required")
		return
	}
	if s.Password == "" {
		s.Password = "student123"
	}

	_, err := db.Exec(`INSERT INTO students (student_id, name, class, section, roll, guardian, phone, password_hash)
	                   VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		s.StudentID, s.Name, s.Class, strings.ToUpper(s.Section), s.Roll, s.Guardian, s.Phone, hashPassword(s.Password))
	if err != nil {
		sendError(w, 400, "Could not add student. The Student ID may already exist or the class is not 1-10.")
		return
	}
	sendJSON(w, 201, map[string]string{"message": "Student added"})
}

// ---------- Results ----------

// adminListResults: /api/admin/results?student=2026001
func adminListResults(w http.ResponseWriter, r *http.Request, userID int) {
	var s Student
	err := db.QueryRow("SELECT id, student_id, name, class, section, roll FROM students WHERE student_id = $1",
		r.URL.Query().Get("student")).Scan(&s.ID, &s.StudentID, &s.Name, &s.Class, &s.Section, &s.Roll)
	if err != nil {
		sendError(w, 404, "No student with this ID")
		return
	}
	sendJSON(w, 200, map[string]any{"student": s, "exams": getExamResults(s.ID)})
}

type resultForm struct {
	StudentID string `json:"student_id"`
	Exam      string `json:"exam"`
	Subject   string `json:"subject"`
	Marks     int    `json:"marks"`
}

// adminSaveResult adds marks. If marks for the same exam and subject exist, they are updated.
func adminSaveResult(w http.ResponseWriter, r *http.Request, userID int) {
	var f resultForm
	if readJSON(r, &f) != nil || f.Exam == "" || f.Subject == "" || f.Marks < 0 || f.Marks > 100 {
		sendError(w, 400, "Fill in exam, subject and marks (0-100)")
		return
	}

	var id int
	if db.QueryRow("SELECT id FROM students WHERE student_id = $1", f.StudentID).Scan(&id) != nil {
		sendError(w, 404, "No student with this ID")
		return
	}

	_, err := db.Exec(`INSERT INTO results (student_id, exam, subject, marks) VALUES ($1, $2, $3, $4)
	                   ON CONFLICT (student_id, exam, subject) DO UPDATE SET marks = EXCLUDED.marks`,
		id, strings.TrimSpace(f.Exam), strings.TrimSpace(f.Subject), f.Marks)
	if err != nil {
		sendError(w, 500, "Could not save marks")
		return
	}
	sendJSON(w, 201, map[string]string{"message": "Marks saved"})
}

// ---------- Teachers, notices, activities ----------

func adminAddTeacher(w http.ResponseWriter, r *http.Request, userID int) {
	var t Teacher
	if readJSON(r, &t) != nil || t.Name == "" || t.Designation == "" || t.Subject == "" {
		sendError(w, 400, "Name, designation and subject are required")
		return
	}
	_, err := db.Exec("INSERT INTO teachers (name, designation, subject, qualification) VALUES ($1, $2, $3, $4)",
		t.Name, t.Designation, t.Subject, t.Qualification)
	if err != nil {
		sendError(w, 500, "Could not add teacher")
		return
	}
	sendJSON(w, 201, map[string]string{"message": "Teacher added"})
}

func adminAddNotice(w http.ResponseWriter, r *http.Request, userID int) {
	var n Notice
	if readJSON(r, &n) != nil || n.Title == "" {
		sendError(w, 400, "Title is required")
		return
	}
	_, err := db.Exec("INSERT INTO notices (title, body, important) VALUES ($1, $2, $3)", n.Title, n.Body, n.Important)
	if err != nil {
		sendError(w, 500, "Could not add notice")
		return
	}
	sendJSON(w, 201, map[string]string{"message": "Notice published"})
}

func adminAddActivity(w http.ResponseWriter, r *http.Request, userID int) {
	var a Activity
	if readJSON(r, &a) != nil || a.Title == "" || a.Category == "" {
		sendError(w, 400, "Title and category are required")
		return
	}
	_, err := db.Exec("INSERT INTO activities (title, category, description, schedule) VALUES ($1, $2, $3, $4)",
		a.Title, a.Category, a.Description, a.Schedule)
	if err != nil {
		sendError(w, 500, "Could not add activity")
		return
	}
	sendJSON(w, 201, map[string]string{"message": "Activity added"})
}

// deleteRow makes a delete handler for one table, for example DELETE /api/admin/teachers/5.
// The table name always comes from main.go, never from the user, so it is safe.
func deleteRow(table string) protectedHandler {
	return func(w http.ResponseWriter, r *http.Request, userID int) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			sendError(w, 400, "Invalid id")
			return
		}
		db.Exec("DELETE FROM "+table+" WHERE id = $1", id)
		sendJSON(w, 200, map[string]string{"message": "Deleted"})
	}
}
