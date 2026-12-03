package repositories

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"

	"github.com/stjoseph-khulna/school-website/backend/models"
	"github.com/stjoseph-khulna/school-website/backend/utils"
)

type ResultRepo struct{ DB *sql.DB }

func (r *ResultRepo) LatestSession(ctx context.Context, fallback int) (int, error) {
	var y int
	err := r.DB.QueryRowContext(ctx, `SELECT COALESCE(MAX(session_year), $1::int) FROM enrollments`, fallback).Scan(&y)
	return y, err
}

func (r *ResultRepo) Subjects(ctx context.Context, classLevel int) ([]models.Subject, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT s.id, s.code, s.name, cs.full_marks, cs.display_order
		FROM class_subjects cs JOIN subjects s ON s.id = cs.subject_id
		WHERE cs.class_level = $1 ORDER BY cs.display_order, s.name`, classLevel)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.Subject{}
	for rows.Next() {
		var s models.Subject
		if err := rows.Scan(&s.ID, &s.Code, &s.Name, &s.FullMarks, &s.DisplayOrder); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

const examCols = `x.id, x.session_year, x.term, x.name, to_char(x.exam_date, 'YYYY-MM-DD'), x.is_published,
	(SELECT COUNT(*) FROM results r WHERE r.exam_id = x.id)`

func scanExam(sc interface{ Scan(...any) error }, e *models.Exam) error {
	return sc.Scan(&e.ID, &e.SessionYear, &e.Term, &e.Name, &e.ExamDate, &e.IsPublished, &e.ResultCount)
}

func (r *ResultRepo) Exams(ctx context.Context) ([]models.Exam, error) {
	rows, err := r.DB.QueryContext(ctx, "SELECT "+examCols+" FROM exams x ORDER BY x.session_year DESC, x.exam_date DESC NULLS LAST, x.id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.Exam{}
	for rows.Next() {
		var e models.Exam
		if err := scanExam(rows, &e); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (r *ResultRepo) Exam(ctx context.Context, id int64) (*models.Exam, error) {
	var e models.Exam
	err := scanExam(r.DB.QueryRowContext(ctx, "SELECT "+examCols+" FROM exams x WHERE x.id = $1", id), &e)
	return &e, utils.TranslateDBError(err)
}

func (r *ResultRepo) CreateExam(ctx context.Context, e models.Exam) (int64, error) {
	var id int64
	var date any
	if e.ExamDate != nil && *e.ExamDate != "" {
		date = *e.ExamDate
	}
	err := r.DB.QueryRowContext(ctx, `INSERT INTO exams (session_year, term, name, exam_date, is_published)
		VALUES ($1, $2, $3, $4, $5) RETURNING id`, e.SessionYear, e.Term, e.Name, date, e.IsPublished).Scan(&id)
	return id, utils.TranslateDBError(err)
}

func (r *ResultRepo) SetExamPublished(ctx context.Context, id int64, published bool) error {
	return expectOne(r.DB.ExecContext(ctx, `UPDATE exams SET is_published = $1 WHERE id = $2`, published, id))
}

// MarkSheet builds the students × subjects grid for one exam, class and section.
func (r *ResultRepo) MarkSheet(ctx context.Context, examID int64, classLevel int, section string) (*models.MarkSheet, error) {
	exam, err := r.Exam(ctx, examID)
	if err != nil {
		return nil, err
	}
	subjects, err := r.Subjects(ctx, classLevel)
	if err != nil {
		return nil, err
	}
	sheet := &models.MarkSheet{Exam: *exam, Class: classLevel, Section: section, Subjects: subjects, Students: []models.MarkSheetStudent{}}

	rows, err := r.DB.QueryContext(ctx, `
		SELECT s.id, s.student_code, s.full_name, e.roll, es.gpa::float8
		FROM enrollments e JOIN students s ON s.id = e.student_id
		LEFT JOIN exam_summaries es ON es.enrollment_id = e.id AND es.exam_id = $1
		WHERE e.session_year = $2 AND e.class_level = $3 AND e.section = $4 AND s.is_active
		ORDER BY e.roll`, examID, exam.SessionYear, classLevel, section)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	pos := map[int64]int{}
	for rows.Next() {
		var st models.MarkSheetStudent
		if err := rows.Scan(&st.StudentID, &st.StudentCode, &st.FullName, &st.Roll, &st.GPA); err != nil {
			return nil, err
		}
		st.Marks = map[string]float64{}
		pos[st.StudentID] = len(sheet.Students)
		sheet.Students = append(sheet.Students, st)
	}
	rows.Close()

	mrows, err := r.DB.QueryContext(ctx, `
		SELECT e.student_id, r.subject_id, r.marks::float8
		FROM results r JOIN enrollments e ON e.id = r.enrollment_id
		WHERE r.exam_id = $1 AND e.class_level = $2 AND e.section = $3`, examID, classLevel, section)
	if err != nil {
		return nil, err
	}
	defer mrows.Close()
	for mrows.Next() {
		var sid, subj int64
		var m float64
		if err := mrows.Scan(&sid, &subj, &m); err != nil {
			return nil, err
		}
		if i, ok := pos[sid]; ok {
			sheet.Students[i].Marks[strconv.FormatInt(subj, 10)] = m
		}
	}
	return sheet, mrows.Err()
}

// SaveMarks validates and upserts every entry in ONE transaction. If any entry is
// invalid nothing is saved and the list of problems is returned.
func (r *ResultRepo) SaveMarks(ctx context.Context, examID int64, entries []models.MarkEntry, teacherAccountID int64) (saved, removed int, err error) {
	exam, err := r.Exam(ctx, examID)
	if err != nil {
		return 0, 0, err
	}
	err = withTx(ctx, r.DB, func(tx *sql.Tx) error {
		problems := map[string]string{}
		type enr struct{ id, class int64 }
		enrCache := map[int64]*enr{}
		for i, en := range entries {
			key := fmt.Sprintf("row_%d", i+1)
			e, ok := enrCache[en.StudentID]
			if !ok {
				e = &enr{}
				qerr := tx.QueryRowContext(ctx, `SELECT id, class_level FROM enrollments WHERE student_id = $1 AND session_year = $2`,
					en.StudentID, exam.SessionYear).Scan(&e.id, &e.class)
				if qerr == sql.ErrNoRows {
					e = nil
				} else if qerr != nil {
					return qerr
				}
				enrCache[en.StudentID] = e
			}
			if e == nil {
				problems[key] = fmt.Sprintf("Student %d is not enrolled in session %d.", en.StudentID, exam.SessionYear)
				continue
			}
			var full int64
			qerr := tx.QueryRowContext(ctx, `SELECT full_marks FROM class_subjects WHERE class_level = $1 AND subject_id = $2`,
				e.class, en.SubjectID).Scan(&full)
			if qerr == sql.ErrNoRows {
				problems[key] = fmt.Sprintf("Subject %d is not taught in Class %d.", en.SubjectID, e.class)
				continue
			} else if qerr != nil {
				return qerr
			}
			if en.Marks == nil {
				res, derr := tx.ExecContext(ctx, `DELETE FROM results WHERE enrollment_id = $1 AND exam_id = $2 AND subject_id = $3`, e.id, examID, en.SubjectID)
				if derr != nil {
					return derr
				}
				n, _ := res.RowsAffected()
				removed += int(n)
				continue
			}
			if *en.Marks < 0 || *en.Marks > float64(full) {
				problems[key] = fmt.Sprintf("Marks must be between 0 and %d.", full)
				continue
			}
			if _, xerr := tx.ExecContext(ctx, `
				INSERT INTO results (enrollment_id, exam_id, subject_id, marks, full_marks, entered_by)
				VALUES ($1, $2, $3, $4, $5, $6)
				ON CONFLICT (enrollment_id, exam_id, subject_id)
				DO UPDATE SET marks = EXCLUDED.marks, full_marks = EXCLUDED.full_marks, entered_by = EXCLUDED.entered_by`,
				e.id, examID, en.SubjectID, *en.Marks, full, teacherAccountID); xerr != nil {
				return xerr
			}
			saved++
		}
		if len(problems) > 0 {
			saved, removed = 0, 0
			return utils.ValidationError(problems)
		}
		return nil
	})
	return saved, removed, err
}

// Lookup maps for CSV import.
func (r *ResultRepo) StudentIDsByCode(ctx context.Context) (map[string]int64, error) {
	return codeMap(ctx, r.DB, `SELECT UPPER(student_code), id FROM students`)
}

func (r *ResultRepo) SubjectIDsByCode(ctx context.Context) (map[string]int64, error) {
	return codeMap(ctx, r.DB, `SELECT UPPER(code), id FROM subjects`)
}

func codeMap(ctx context.Context, db *sql.DB, q string) (map[string]int64, error) {
	rows, err := db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	m := map[string]int64{}
	for rows.Next() {
		var k string
		var v int64
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		m[k] = v
	}
	return m, rows.Err()
}

// ClassStats returns per-class figures for one exam (for the teacher charts).
func (r *ResultRepo) ClassStats(ctx context.Context, examID int64) ([]models.ClassStat, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT class_level, COUNT(*),
		       ROUND(AVG(gpa), 2)::float8,
		       ROUND(100.0 * SUM(CASE WHEN has_fail THEN 0 ELSE 1 END) / COUNT(*), 1)::float8,
		       SUM(CASE WHEN gpa >= 5 THEN 1 ELSE 0 END)
		FROM exam_summaries WHERE exam_id = $1
		GROUP BY class_level ORDER BY class_level`, examID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.ClassStat{}
	for rows.Next() {
		var c models.ClassStat
		if err := rows.Scan(&c.ClassLevel, &c.Students, &c.AvgGPA, &c.PassRate, &c.GoldenA); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// EnrollmentCounts returns number of active students per class for a session
// (aggregate only — safe for the public homepage).
func (r *ResultRepo) EnrollmentCounts(ctx context.Context, session int) ([]models.ClassStat, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT e.class_level, COUNT(*) FROM enrollments e JOIN students s ON s.id = e.student_id
		WHERE e.session_year = $1 AND s.is_active GROUP BY e.class_level ORDER BY e.class_level`, session)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.ClassStat{}
	for rows.Next() {
		var c models.ClassStat
		if err := rows.Scan(&c.ClassLevel, &c.Students); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}
