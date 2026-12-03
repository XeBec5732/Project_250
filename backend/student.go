package main

import "net/http"

type SubjectResult struct {
	Subject    string  `json:"subject"`
	Marks      int     `json:"marks"`
	Grade      string  `json:"grade"`
	GradePoint float64 `json:"grade_point"`
}

type ExamResult struct {
	ExamID   int             `json:"exam_id"`
	ExamName string          `json:"exam_name"`
	Year     int             `json:"year"`
	Class    int             `json:"class"`
	Total    int             `json:"total"`
	GPA      float64         `json:"gpa"`
	Grade    string          `json:"grade"`
	Position int             `json:"position"`
	Subjects []SubjectResult `json:"subjects"`
}

// getResults collects all results of a student, exam by exam.
// Students see only published exams; teachers see all.
func getResults(studentID int, onlyPublished bool) []ExamResult {
	rows, err := db.Query(`SELECT e.id, e.name, e.year, r.class, r.subject, r.marks
		FROM results r JOIN exams e ON e.id = r.exam_id
		WHERE r.student_id = $1 AND (e.published OR NOT $2)
		ORDER BY e.year DESC, e.id DESC, r.id`, studentID, onlyPublished)
	if err != nil {
		return nil
	}
	defer rows.Close()

	results := []ExamResult{}
	for rows.Next() {
		var examID, year, class, marks int
		var examName, subject string
		rows.Scan(&examID, &examName, &year, &class, &subject, &marks)

		// start a new exam when the exam id changes
		if len(results) == 0 || results[len(results)-1].ExamID != examID {
			results = append(results, ExamResult{ExamID: examID, ExamName: examName, Year: year, Class: class})
		}
		g, point := grade(marks)
		current := &results[len(results)-1]
		current.Subjects = append(current.Subjects, SubjectResult{subject, marks, g, point})
		current.Total += marks
	}

	// GPA, letter grade and position in the section for every exam
	var section string
	db.QueryRow("SELECT section FROM students WHERE id = $1", studentID).Scan(&section)
	for i := range results {
		points := []float64{}
		for _, s := range results[i].Subjects {
			points = append(points, s.GradePoint)
		}
		results[i].GPA = gpa(points)
		results[i].Grade = gpaToGrade(results[i].GPA)

		// position = how many students in the same class and section got a higher total, plus 1
		db.QueryRow(`SELECT COUNT(*) + 1 FROM (
				SELECT r.student_id, SUM(r.marks) AS total FROM results r JOIN students s ON s.id = r.student_id
				WHERE r.exam_id = $1 AND r.class = $2 AND s.section = $3 GROUP BY r.student_id
			) t WHERE t.total > $4`,
			results[i].ExamID, results[i].Class, section, results[i].Total).Scan(&results[i].Position)
	}
	return results
}

// GET /api/student/profile
func studentProfile(w http.ResponseWriter, r *http.Request, studentID int) {
	var s Student
	scanStudent(db.QueryRow("SELECT "+studentColumns+" FROM students WHERE id = $1", studentID), &s)
	achievements, _ := db.Query("SELECT title, category, year FROM achievements WHERE student_id = $1 ORDER BY year DESC", studentID)
	sendJSON(w, 200, map[string]any{"student": s, "achievements": rowsToList(achievements)})
}

// GET /api/student/results - the student id comes from the login session,
// so a student can only ever see their own results.
func studentResults(w http.ResponseWriter, r *http.Request, studentID int) {
	sendJSON(w, 200, getResults(studentID, true))
}
