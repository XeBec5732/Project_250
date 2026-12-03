package main

import (
	"math"
	"net/http"
)

type Student struct {
	ID        int    `json:"id"`
	StudentID string `json:"student_id"`
	Name      string `json:"name"`
	Class     int    `json:"class"`
	Section   string `json:"section"`
	Roll      int    `json:"roll"`
	Guardian  string `json:"guardian"`
	Phone     string `json:"phone"`
}

type SubjectResult struct {
	ID      int     `json:"id"`
	Subject string  `json:"subject"`
	Marks   int     `json:"marks"`
	Grade   string  `json:"grade"`
	Point   float64 `json:"point"`
}

type ExamResult struct {
	Exam     string          `json:"exam"`
	Subjects []SubjectResult `json:"subjects"`
	Total    int             `json:"total"`
	GPA      float64         `json:"gpa"`
	Grade    string          `json:"grade"`
}

// studentResult sends the logged-in student's profile and all their exam results
func studentResult(w http.ResponseWriter, r *http.Request, userID int) {
	var s Student
	err := db.QueryRow("SELECT id, student_id, name, class, section, roll, guardian, phone FROM students WHERE id = $1", userID).
		Scan(&s.ID, &s.StudentID, &s.Name, &s.Class, &s.Section, &s.Roll, &s.Guardian, &s.Phone)
	if err != nil {
		sendError(w, 404, "Student not found")
		return
	}

	sendJSON(w, 200, map[string]any{
		"student": s,
		"exams":   getExamResults(userID),
	})
}

// getExamResults reads all marks of one student and groups them by exam
func getExamResults(studentID int) []ExamResult {
	rows, err := db.Query("SELECT id, exam, subject, marks FROM results WHERE student_id = $1 ORDER BY exam, id", studentID)
	if err != nil {
		return []ExamResult{}
	}
	defer rows.Close()

	exams := []ExamResult{}
	for rows.Next() {
		var exam string
		var sr SubjectResult
		rows.Scan(&sr.ID, &exam, &sr.Subject, &sr.Marks)
		sr.Grade, sr.Point = grade(sr.Marks)

		// start a new exam when the exam name changes
		if len(exams) == 0 || exams[len(exams)-1].Exam != exam {
			exams = append(exams, ExamResult{Exam: exam})
		}
		current := &exams[len(exams)-1]
		current.Subjects = append(current.Subjects, sr)
		current.Total += sr.Marks
	}

	// GPA = average grade point. If any subject is F, the GPA is 0.
	for i := range exams {
		sum := 0.0
		failed := false
		for _, sub := range exams[i].Subjects {
			sum += sub.Point
			if sub.Point == 0 {
				failed = true
			}
		}
		gpa := sum / float64(len(exams[i].Subjects))
		if failed {
			gpa = 0
		}
		exams[i].GPA = math.Round(gpa*100) / 100
		exams[i].Grade = gradeFromGPA(exams[i].GPA)
	}
	return exams
}
