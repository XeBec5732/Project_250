package main

import (
	"encoding/csv"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

type Student struct {
	ID          int    `json:"id"`
	StudentCode string `json:"student_code"`
	Name        string `json:"name"`
	Class       int    `json:"class"`
	Section     string `json:"section"`
	Roll        int    `json:"roll"`
	Session     int    `json:"session"`
	FatherName  string `json:"father_name"`
	MotherName  string `json:"mother_name"`
	Address     string `json:"address"`
	BloodGroup  string `json:"blood_group"`
	Phone       string `json:"phone"`
	Comments    string `json:"comments"`
}

const studentColumns = `id, student_code, name, class, section, roll, session,
	COALESCE(father_name, ''), COALESCE(mother_name, ''), COALESCE(address, ''),
	COALESCE(blood_group, ''), COALESCE(phone, ''), COALESCE(comments, '')`

func scanStudent(row interface{ Scan(...any) error }, s *Student) error {
	return row.Scan(&s.ID, &s.StudentCode, &s.Name, &s.Class, &s.Section, &s.Roll, &s.Session,
		&s.FatherName, &s.MotherName, &s.Address, &s.BloodGroup, &s.Phone, &s.Comments)
}

// GET /api/teacher/students?class=7&section=A&search=rahim
func listStudents(w http.ResponseWriter, r *http.Request, teacherID int) {
	class, _ := strconv.Atoi(r.URL.Query().Get("class"))
	section := r.URL.Query().Get("section")
	search := "%" + r.URL.Query().Get("search") + "%"

	rows, err := db.Query(`SELECT `+studentColumns+` FROM students
		WHERE ($1 = 0 OR class = $1) AND ($2 = '' OR section = $2) AND (name ILIKE $3 OR student_code ILIKE $3)
		ORDER BY class, section, roll`, class, section, search)
	if err != nil {
		sendError(w, 500, err.Error())
		return
	}
	defer rows.Close()

	students := []Student{}
	for rows.Next() {
		var s Student
		scanStudent(rows, &s)
		students = append(students, s)
	}
	sendJSON(w, 200, students)
}

// GET /api/teacher/students/{id} - one student with results and achievements
func getStudent(w http.ResponseWriter, r *http.Request, teacherID int) {
	var s Student
	if err := scanStudent(db.QueryRow("SELECT "+studentColumns+" FROM students WHERE id = $1", getID(r)), &s); err != nil {
		sendError(w, 404, "Student not found")
		return
	}
	achievements, _ := db.Query("SELECT id, title, category, year FROM achievements WHERE student_id = $1", s.ID)
	sendJSON(w, 200, map[string]any{
		"student":      s,
		"results":      getResults(s.ID, false),
		"achievements": rowsToList(achievements),
	})
}

// checkStudent makes sure the important fields are filled in correctly
func checkStudent(s *Student) string {
	s.Name = strings.TrimSpace(s.Name)
	s.Section = strings.ToUpper(strings.TrimSpace(s.Section))
	if len(s.Name) < 3 {
		return "Please write the student's full name"
	}
	if s.Class < 1 || s.Class > 10 {
		return "Class must be between 1 and 10"
	}
	if s.Section != "A" && s.Section != "B" && s.Section != "C" {
		return "Section must be A, B or C"
	}
	if s.Roll < 1 {
		return "Roll must be a positive number"
	}
	if s.Session == 0 {
		s.Session = 2026
	}
	return ""
}

// POST /api/teacher/students
func addStudent(w http.ResponseWriter, r *http.Request, teacherID int) {
	var s Student
	readJSON(r, &s)
	if msg := checkStudent(&s); msg != "" {
		sendError(w, 400, msg)
		return
	}
	// login ID, for example S202607A05 = session 2026, class 07, section A, roll 05
	s.StudentCode = fmt.Sprintf("S%d%02d%s%02d", s.Session, s.Class, s.Section, s.Roll)

	err := db.QueryRow(`INSERT INTO students (student_code, name, class, section, roll, session,
		father_name, mother_name, address, blood_group, phone, comments, password_hash)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13) RETURNING id`,
		s.StudentCode, s.Name, s.Class, s.Section, s.Roll, s.Session, s.FatherName, s.MotherName,
		s.Address, s.BloodGroup, s.Phone, s.Comments, hashPassword("student123")).Scan(&s.ID)
	if err != nil {
		sendError(w, 400, "This roll is already taken in that class and section")
		return
	}
	sendJSON(w, 201, s)
}

// PUT /api/teacher/students/{id}
func updateStudent(w http.ResponseWriter, r *http.Request, teacherID int) {
	var s Student
	readJSON(r, &s)
	if msg := checkStudent(&s); msg != "" {
		sendError(w, 400, msg)
		return
	}
	_, err := db.Exec(`UPDATE students SET name=$1, class=$2, section=$3, roll=$4, session=$5, father_name=$6,
		mother_name=$7, address=$8, blood_group=$9, phone=$10, comments=$11 WHERE id = $12`,
		s.Name, s.Class, s.Section, s.Roll, s.Session, s.FatherName, s.MotherName,
		s.Address, s.BloodGroup, s.Phone, s.Comments, getID(r))
	if err != nil {
		sendError(w, 400, "This roll is already taken in that class and section")
		return
	}
	sendJSON(w, 200, map[string]string{"message": "Student updated"})
}

func deleteStudent(w http.ResponseWriter, r *http.Request, teacherID int) {
	db.Exec("DELETE FROM students WHERE id = $1", getID(r)) // results and achievements are deleted too (CASCADE)
	sendJSON(w, 200, map[string]string{"message": "Student deleted"})
}

func setStudentPassword(w http.ResponseWriter, r *http.Request, teacherID int) {
	var body struct {
		Password string `json:"password"`
	}
	readJSON(r, &body)
	if len(body.Password) < 6 {
		sendError(w, 400, "Password must be at least 6 characters")
		return
	}
	db.Exec("UPDATE students SET password_hash = $1 WHERE id = $2", hashPassword(body.Password), getID(r))
	sendJSON(w, 200, map[string]string{"message": "Password set"})
}

func addAchievement(w http.ResponseWriter, r *http.Request, teacherID int) {
	var a struct {
		StudentID int    `json:"student_id"`
		Title     string `json:"title"`
		Category  string `json:"category"`
		Year      int    `json:"year"`
	}
	readJSON(r, &a)
	if a.Title == "" {
		sendError(w, 400, "Title is required")
		return
	}
	_, err := db.Exec("INSERT INTO achievements (student_id, title, category, year) VALUES ($1, $2, $3, $4)",
		a.StudentID, a.Title, a.Category, a.Year)
	if err != nil {
		sendError(w, 400, "Student not found")
		return
	}
	sendJSON(w, 201, map[string]string{"message": "Achievement added"})
}

func deleteAchievement(w http.ResponseWriter, r *http.Request, teacherID int) {
	db.Exec("DELETE FROM achievements WHERE id = $1", getID(r))
	sendJSON(w, 200, map[string]string{"message": "Deleted"})
}

// ---------- exams ----------

func listExams(w http.ResponseWriter, r *http.Request, teacherID int) {
	queryList(w, `SELECT e.id, e.name, e.year, e.published, COUNT(r.id) AS marks_entered
		FROM exams e LEFT JOIN results r ON r.exam_id = e.id
		GROUP BY e.id ORDER BY e.year DESC, e.id DESC`)
}

func addExam(w http.ResponseWriter, r *http.Request, teacherID int) {
	var e struct {
		Name string `json:"name"`
		Year int    `json:"year"`
	}
	readJSON(r, &e)
	if e.Name == "" || e.Year < 2000 {
		sendError(w, 400, "Write the exam name and year")
		return
	}
	db.Exec("INSERT INTO exams (name, year) VALUES ($1, $2)", e.Name, e.Year)
	sendJSON(w, 201, map[string]string{"message": "Exam added"})
}

// PUT /api/teacher/exams/{id}  body: {"published": true}
func publishExam(w http.ResponseWriter, r *http.Request, teacherID int) {
	var body struct {
		Published bool `json:"published"`
	}
	readJSON(r, &body)
	db.Exec("UPDATE exams SET published = $1 WHERE id = $2", body.Published, getID(r))
	sendJSON(w, 200, map[string]string{"message": "Exam updated"})
}

// ---------- marks ----------

// GET /api/teacher/marks?exam=4&class=7&section=A
// Returns the subjects, the students and the marks already entered.
func getMarkSheet(w http.ResponseWriter, r *http.Request, teacherID int) {
	exam, _ := strconv.Atoi(r.URL.Query().Get("exam"))
	class, _ := strconv.Atoi(r.URL.Query().Get("class"))
	section := r.URL.Query().Get("section")

	subjects := []string{}
	rows, _ := db.Query("SELECT name FROM subjects WHERE class = $1 ORDER BY id", class)
	for rows.Next() {
		var name string
		rows.Scan(&name)
		subjects = append(subjects, name)
	}
	rows.Close()

	studentRows, _ := db.Query("SELECT id, student_code, name, roll FROM students WHERE class = $1 AND section = $2 ORDER BY roll", class, section)
	students := rowsToList(studentRows)

	// marks[studentID][subject] = marks
	marks := map[int]map[string]int{}
	markRows, _ := db.Query(`SELECT r.student_id, r.subject, r.marks FROM results r
		JOIN students s ON s.id = r.student_id
		WHERE r.exam_id = $1 AND s.class = $2 AND s.section = $3`, exam, class, section)
	for markRows.Next() {
		var studentID, mark int
		var subject string
		markRows.Scan(&studentID, &subject, &mark)
		if marks[studentID] == nil {
			marks[studentID] = map[string]int{}
		}
		marks[studentID][subject] = mark
	}
	markRows.Close()

	sendJSON(w, 200, map[string]any{"subjects": subjects, "students": students, "marks": marks})
}

type MarkEntry struct {
	StudentID int    `json:"student_id"`
	Subject   string `json:"subject"`
	Marks     int    `json:"marks"`
}

// saveMarkList saves all marks in one transaction: if one is wrong, nothing is saved.
func saveMarkList(examID int, entries []MarkEntry) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for i, e := range entries {
		if e.Marks < 0 || e.Marks > 100 {
			return fmt.Errorf("row %d: marks must be between 0 and 100", i+1)
		}
		// ON CONFLICT: if the mark already exists we update it instead of adding a new row
		_, err := tx.Exec(`INSERT INTO results (student_id, exam_id, subject, class, marks)
			SELECT id, $2::int, $3::text, class, $4::int FROM students WHERE id = $1
			ON CONFLICT (student_id, exam_id, subject) DO UPDATE SET marks = EXCLUDED.marks`,
			e.StudentID, examID, e.Subject, e.Marks)
		if err != nil {
			return fmt.Errorf("row %d: %v", i+1, err)
		}
	}
	return tx.Commit()
}

// POST /api/teacher/marks  body: {"exam_id": 4, "marks": [{"student_id": 1, "subject": "Bangla", "marks": 78}]}
func saveMarks(w http.ResponseWriter, r *http.Request, teacherID int) {
	var body struct {
		ExamID int         `json:"exam_id"`
		Marks  []MarkEntry `json:"marks"`
	}
	readJSON(r, &body)
	if err := saveMarkList(body.ExamID, body.Marks); err != nil {
		sendError(w, 400, err.Error())
		return
	}
	sendJSON(w, 200, map[string]any{"message": "Marks saved", "count": len(body.Marks)})
}

// POST /api/teacher/marks/upload - CSV file with lines: student_code,subject,marks
func uploadMarksCSV(w http.ResponseWriter, r *http.Request, teacherID int) {
	examID, _ := strconv.Atoi(r.FormValue("exam_id"))
	file, _, err := r.FormFile("file")
	if err != nil {
		sendError(w, 400, "Please choose a CSV file")
		return
	}
	defer file.Close()

	lines, err := csv.NewReader(file).ReadAll()
	if err != nil {
		sendError(w, 400, "This is not a valid CSV file")
		return
	}

	entries := []MarkEntry{}
	for i, line := range lines {
		if i == 0 && strings.EqualFold(line[0], "student_code") {
			continue // skip the header line
		}
		if len(line) < 3 {
			sendError(w, 400, fmt.Sprintf("Line %d needs 3 columns", i+1))
			return
		}
		var studentID int
		if db.QueryRow("SELECT id FROM students WHERE student_code = $1", strings.TrimSpace(line[0])).Scan(&studentID) != nil {
			sendError(w, 400, fmt.Sprintf("Line %d: student %s not found", i+1, line[0]))
			return
		}
		marks, err := strconv.Atoi(strings.TrimSpace(line[2]))
		if err != nil {
			sendError(w, 400, fmt.Sprintf("Line %d: marks must be a number", i+1))
			return
		}
		entries = append(entries, MarkEntry{StudentID: studentID, Subject: strings.TrimSpace(line[1]), Marks: marks})
	}

	if err := saveMarkList(examID, entries); err != nil {
		sendError(w, 400, err.Error())
		return
	}
	sendJSON(w, 200, map[string]any{"message": "CSV uploaded", "count": len(entries)})
}

// GET /api/teacher/summary?exam=3 - average marks of every class (for the chart)
func classSummary(w http.ResponseWriter, r *http.Request, teacherID int) {
	exam, _ := strconv.Atoi(r.URL.Query().Get("exam"))
	queryList(w, `SELECT class, ROUND(AVG(marks)) AS average, COUNT(DISTINCT student_id) AS students
		FROM results WHERE exam_id = $1 GROUP BY class ORDER BY class`, exam)
}
