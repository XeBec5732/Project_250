package models

import "time"

// TeacherAccount is a teacher's login, joined with the public teacher profile.
type TeacherAccount struct {
	ID           int64      `json:"id"`
	TeacherID    int64      `json:"teacher_id"`
	Username     string     `json:"username"`
	FullName     string     `json:"full_name"`
	Designation  string     `json:"designation"`
	Subject      string     `json:"subject"`
	IsActive     bool       `json:"is_active"`
	LastLoginAt  *time.Time `json:"last_login_at"`
	HasPassword  bool       `json:"has_password"`
	PasswordHash string     `json:"-"`
}

// Student is a student's identity plus their enrollment for the requested session.
type Student struct {
	ID            int64      `json:"id"`
	StudentCode   string     `json:"student_code"`
	FullName      string     `json:"full_name"`
	Gender        string     `json:"gender"`
	DateOfBirth   *string    `json:"date_of_birth"`
	FatherName    string     `json:"father_name"`
	MotherName    string     `json:"mother_name"`
	GuardianPhone string     `json:"guardian_phone"`
	Address       string     `json:"address"`
	BloodGroup    string     `json:"blood_group"`
	PhotoURL      string     `json:"photo_url"`
	Comments      string     `json:"comments"`
	IsActive      bool       `json:"is_active"`
	IsDemo        bool       `json:"is_demo"`
	LastLoginAt   *time.Time `json:"last_login_at"`
	SessionYear   *int64     `json:"session_year"`
	ClassLevel    *int64     `json:"class_level"`
	Section       *string    `json:"section"`
	Roll          *int64     `json:"roll"`
	EnrollmentID  *int64     `json:"enrollment_id"`
	LatestGPA     *float64   `json:"latest_gpa,omitempty"`
	PasswordHash  string     `json:"-"`
}

type StudentInput struct {
	FullName      string `json:"full_name"`
	Gender        string `json:"gender"`
	DateOfBirth   string `json:"date_of_birth"`
	FatherName    string `json:"father_name"`
	MotherName    string `json:"mother_name"`
	GuardianPhone string `json:"guardian_phone"`
	Address       string `json:"address"`
	BloodGroup    string `json:"blood_group"`
	PhotoURL      string `json:"photo_url"`
	Comments      string `json:"comments"`
	IsActive      *bool  `json:"is_active"`
	SessionYear   int    `json:"session_year"`
	ClassLevel    int    `json:"class_level"`
	Section       string `json:"section"`
	Roll          int    `json:"roll"`
	Password      string `json:"password"` // optional on create: initial password
}

type StudentFilter struct {
	Session    int
	ClassLevel int
	Section    string
	Search     string
	Limit      int
	Offset     int
}

var BloodGroups = []string{"", "A+", "A-", "B+", "B-", "AB+", "AB-", "O+", "O-"}
var Sections = []string{"A", "B", "C", "D"}

type Subject struct {
	ID           int64  `json:"id"`
	Code         string `json:"code"`
	Name         string `json:"name"`
	FullMarks    int64  `json:"full_marks"`
	DisplayOrder int64  `json:"display_order"`
}

type Exam struct {
	ID          int64   `json:"id"`
	SessionYear int64   `json:"session_year"`
	Term        string  `json:"term"`
	Name        string  `json:"name"`
	ExamDate    *string `json:"exam_date"`
	IsPublished bool    `json:"is_published"`
	ResultCount int64   `json:"result_count"`
}

var ExamTerms = []string{"first_term", "half_yearly", "second_term", "annual", "test", "pre_test"}

// SubjectResult is one line of a mark sheet.
type SubjectResult struct {
	SubjectID   int64   `json:"subject_id"`
	SubjectCode string  `json:"subject_code"`
	Subject     string  `json:"subject"`
	Marks       float64 `json:"marks"`
	FullMarks   int64   `json:"full_marks"`
	Percentage  float64 `json:"percentage"`
	Grade       string  `json:"grade"`
	GradePoint  float64 `json:"grade_point"`
	ClassAvg    float64 `json:"class_average"`
	ClassHigh   float64 `json:"class_highest"`
}

// ExamResult is a student's complete result for one exam.
type ExamResult struct {
	ExamID          int64           `json:"exam_id"`
	ExamName        string          `json:"exam_name"`
	Term            string          `json:"term"`
	ExamDate        *string         `json:"exam_date"`
	SessionYear     int64           `json:"session_year"`
	ClassLevel      int64           `json:"class_level"`
	Section         string          `json:"section"`
	Roll            int64           `json:"roll"`
	TotalMarks      float64         `json:"total_marks"`
	TotalFullMarks  float64         `json:"total_full_marks"`
	GPA             float64         `json:"gpa"`
	LetterGrade     string          `json:"letter_grade"`
	HasFail         bool            `json:"has_fail"`
	SectionPosition int64           `json:"section_position"`
	SectionSize     int64           `json:"section_size"`
	IsPublished     bool            `json:"is_published"`
	Subjects        []SubjectResult `json:"subjects"`
}

// MarkEntry is one cell submitted from the teacher's mark sheet.
type MarkEntry struct {
	StudentID int64    `json:"student_id"`
	SubjectID int64    `json:"subject_id"`
	Marks     *float64 `json:"marks"` // nil = remove the mark
}

type MarksInput struct {
	ExamID  int64       `json:"exam_id"`
	Entries []MarkEntry `json:"entries"`
}

// MarkSheet is the grid a teacher edits: students × subjects for one exam.
type MarkSheet struct {
	Exam     Exam               `json:"exam"`
	Class    int                `json:"class_level"`
	Section  string             `json:"section"`
	Subjects []Subject          `json:"subjects"`
	Students []MarkSheetStudent `json:"students"`
}

type MarkSheetStudent struct {
	StudentID   int64              `json:"student_id"`
	StudentCode string             `json:"student_code"`
	FullName    string             `json:"full_name"`
	Roll        int64              `json:"roll"`
	Marks       map[string]float64 `json:"marks"` // subject_id → marks
	GPA         *float64           `json:"gpa"`
}

type ClassStat struct {
	ClassLevel int64   `json:"class_level"`
	Students   int64   `json:"students"`
	AvgGPA     float64 `json:"avg_gpa"`
	PassRate   float64 `json:"pass_rate"`
	GoldenA    int64   `json:"a_plus"`
}

// LetterGrade converts a GPA to the Bangladesh letter grade.
func LetterGrade(gpa float64, hasFail bool) string {
	switch {
	case hasFail:
		return "F"
	case gpa >= 5:
		return "A+"
	case gpa >= 4:
		return "A"
	case gpa >= 3.5:
		return "A-"
	case gpa >= 3:
		return "B"
	case gpa >= 2:
		return "C"
	case gpa >= 1:
		return "D"
	}
	return "F"
}
