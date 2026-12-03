package repositories

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/stjoseph-khulna/school-website/backend/models"
	"github.com/stjoseph-khulna/school-website/backend/utils"
)

type StudentRepo struct{ DB *sql.DB }

// studentSelect joins each student with their enrollment for session $1 and the
// GPA of their most recent exam in that session.
const studentSelect = `
SELECT s.id, s.student_code, s.full_name, s.gender, to_char(s.date_of_birth, 'YYYY-MM-DD'),
       s.father_name, s.mother_name, s.guardian_phone, s.address, s.blood_group, s.photo_url,
       s.comments, s.is_active, s.is_demo, s.last_login_at,
       e.session_year, e.class_level, e.section, e.roll, e.id, g.gpa, s.password_hash
FROM students s
LEFT JOIN enrollments e ON e.student_id = s.id AND e.session_year = $1
LEFT JOIN LATERAL (
    SELECT es.gpa::float8 AS gpa FROM exam_summaries es JOIN exams x ON x.id = es.exam_id
    WHERE es.enrollment_id = e.id
    ORDER BY x.exam_date DESC NULLS LAST, x.id DESC LIMIT 1) g ON TRUE`

func scanStudent(sc interface{ Scan(...any) error }, s *models.Student) error {
	return sc.Scan(&s.ID, &s.StudentCode, &s.FullName, &s.Gender, &s.DateOfBirth,
		&s.FatherName, &s.MotherName, &s.GuardianPhone, &s.Address, &s.BloodGroup, &s.PhotoURL,
		&s.Comments, &s.IsActive, &s.IsDemo, &s.LastLoginAt,
		&s.SessionYear, &s.ClassLevel, &s.Section, &s.Roll, &s.EnrollmentID, &s.LatestGPA, &s.PasswordHash)
}

func (r *StudentRepo) List(ctx context.Context, f models.StudentFilter) ([]models.Student, int64, error) {
	args := []any{f.Session}
	var where []string
	if f.ClassLevel > 0 {
		args = append(args, f.ClassLevel)
		where = append(where, fmt.Sprintf("e.class_level = $%d", len(args)))
	}
	if f.Section != "" {
		args = append(args, f.Section)
		where = append(where, fmt.Sprintf("e.section = $%d", len(args)))
	}
	if f.Search != "" {
		args = append(args, "%"+EscapeLike(f.Search)+"%")
		n := len(args)
		where = append(where, fmt.Sprintf("(s.full_name ILIKE $%d OR s.student_code ILIKE $%d OR s.father_name ILIKE $%d)", n, n, n))
	}
	w := ""
	if len(where) > 0 {
		w = " WHERE " + strings.Join(where, " AND ")
	}
	var total int64
	if err := r.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM students s
		LEFT JOIN enrollments e ON e.student_id = s.id AND e.session_year = $1`+w, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	args = append(args, f.Limit, f.Offset)
	q := studentSelect + w + fmt.Sprintf(" ORDER BY e.class_level NULLS LAST, e.section, e.roll, s.full_name LIMIT $%d OFFSET $%d", len(args)-1, len(args))
	rows, err := r.DB.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []models.Student{}
	for rows.Next() {
		var s models.Student
		if err := scanStudent(rows, &s); err != nil {
			return nil, 0, err
		}
		out = append(out, s)
	}
	return out, total, rows.Err()
}

func (r *StudentRepo) Get(ctx context.Context, id int64, session int) (*models.Student, error) {
	var s models.Student
	err := scanStudent(r.DB.QueryRowContext(ctx, studentSelect+" WHERE s.id = $2", session, id), &s)
	return &s, utils.TranslateDBError(err)
}

func (r *StudentRepo) GetByCode(ctx context.Context, code string, session int) (*models.Student, error) {
	var s models.Student
	err := scanStudent(r.DB.QueryRowContext(ctx, studentSelect+" WHERE UPPER(s.student_code) = UPPER($2)", session, code), &s)
	return &s, utils.TranslateDBError(err)
}

func nullDate(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// Create inserts the student and their enrollment in one transaction.
func (r *StudentRepo) Create(ctx context.Context, in models.StudentInput, hash string) (int64, error) {
	var id int64
	err := withTx(ctx, r.DB, func(tx *sql.Tx) error {
		base := fmt.Sprintf("S%d%02d%s%02d", in.SessionYear, in.ClassLevel, in.Section, in.Roll)
		code := base
		var exists bool
		for i := 2; ; i++ {
			if err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM students WHERE student_code = $1)`, code).Scan(&exists); err != nil {
				return err
			}
			if !exists {
				break
			}
			code = fmt.Sprintf("%s-%d", base, i)
		}
		err := tx.QueryRowContext(ctx, `
			INSERT INTO students (student_code, full_name, gender, date_of_birth, father_name, mother_name,
			       guardian_phone, address, blood_group, photo_url, comments, is_active, password_hash)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13) RETURNING id`,
			code, in.FullName, in.Gender, nullDate(in.DateOfBirth), in.FatherName, in.MotherName,
			in.GuardianPhone, in.Address, in.BloodGroup, in.PhotoURL, in.Comments, *in.IsActive, hash).Scan(&id)
		if err != nil {
			return utils.TranslateDBError(err)
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO enrollments (student_id, session_year, class_level, section, roll) VALUES ($1, $2, $3, $4, $5)`,
			id, in.SessionYear, in.ClassLevel, in.Section, in.Roll)
		if err != nil {
			return rollConflict(err)
		}
		return nil
	})
	return id, err
}

// Update replaces the student's details and upserts their enrollment for the session.
func (r *StudentRepo) Update(ctx context.Context, id int64, in models.StudentInput) error {
	return withTx(ctx, r.DB, func(tx *sql.Tx) error {
		if err := expectOne(tx.ExecContext(ctx, `
			UPDATE students SET full_name = $1, gender = $2, date_of_birth = $3, father_name = $4, mother_name = $5,
			       guardian_phone = $6, address = $7, blood_group = $8, photo_url = $9, comments = $10, is_active = $11
			WHERE id = $12`,
			in.FullName, in.Gender, nullDate(in.DateOfBirth), in.FatherName, in.MotherName,
			in.GuardianPhone, in.Address, in.BloodGroup, in.PhotoURL, in.Comments, *in.IsActive, id)); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `
			INSERT INTO enrollments (student_id, session_year, class_level, section, roll) VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (student_id, session_year) DO UPDATE
			SET class_level = EXCLUDED.class_level, section = EXCLUDED.section, roll = EXCLUDED.roll`,
			id, in.SessionYear, in.ClassLevel, in.Section, in.Roll)
		return rollConflict(err)
	})
}

func rollConflict(err error) error {
	if err == nil {
		return nil
	}
	if e := utils.TranslateDBError(err); e != err {
		if apiErr, ok := e.(*utils.APIError); ok && apiErr.Status == 409 {
			return utils.ValidationError(map[string]string{"roll": "This roll number is already used in that class and section."})
		}
		return e
	}
	return err
}

func (r *StudentRepo) Delete(ctx context.Context, id int64) error {
	return expectOne(r.DB.ExecContext(ctx, `DELETE FROM students WHERE id = $1`, id))
}

// SetPassword updates the hash and signs the student out everywhere.
func (r *StudentRepo) SetPassword(ctx context.Context, id int64, hash string) error {
	return withTx(ctx, r.DB, func(tx *sql.Tx) error {
		if err := expectOne(tx.ExecContext(ctx, `UPDATE students SET password_hash = $1 WHERE id = $2`, hash, id)); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `DELETE FROM portal_sessions WHERE student_id = $1`, id)
		return err
	})
}

// Results returns every exam result of a student (all sessions), newest first,
// with subject lines and class average/highest for comparison charts.
func (r *StudentRepo) Results(ctx context.Context, studentID int64, publishedOnly bool) ([]models.ExamResult, error) {
	pub := ""
	if publishedOnly {
		pub = " AND x.is_published"
	}
	rows, err := r.DB.QueryContext(ctx, `
		SELECT x.id, x.name, x.term, to_char(x.exam_date, 'YYYY-MM-DD'), x.session_year, x.is_published,
		       es.class_level, es.section, es.roll, es.total_marks::float8, es.total_full_marks::float8,
		       es.gpa::float8, es.has_fail, es.section_position,
		       (SELECT COUNT(*) FROM exam_summaries e2
		         WHERE e2.exam_id = es.exam_id AND e2.class_level = es.class_level AND e2.section = es.section)
		FROM exam_summaries es JOIN exams x ON x.id = es.exam_id
		WHERE es.student_id = $1`+pub+`
		ORDER BY x.session_year DESC, x.exam_date DESC NULLS LAST, x.id DESC`, studentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []models.ExamResult{}
	idx := map[int64]int{}
	for rows.Next() {
		var e models.ExamResult
		if err := rows.Scan(&e.ExamID, &e.ExamName, &e.Term, &e.ExamDate, &e.SessionYear, &e.IsPublished,
			&e.ClassLevel, &e.Section, &e.Roll, &e.TotalMarks, &e.TotalFullMarks,
			&e.GPA, &e.HasFail, &e.SectionPosition, &e.SectionSize); err != nil {
			return nil, err
		}
		e.LetterGrade = models.LetterGrade(e.GPA, e.HasFail)
		e.Subjects = []models.SubjectResult{}
		idx[e.ExamID] = len(list)
		list = append(list, e)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()

	lines, err := r.DB.QueryContext(ctx, `
		SELECT r.exam_id, s.id, s.code, s.name, r.marks::float8, r.full_marks, r.percentage::float8,
		       r.grade, r.grade_point::float8, c.avg_marks, c.max_marks
		FROM results r
		JOIN enrollments en ON en.id = r.enrollment_id
		JOIN subjects s ON s.id = r.subject_id
		LEFT JOIN class_subjects cs ON cs.class_level = en.class_level AND cs.subject_id = r.subject_id
		JOIN LATERAL (
		    SELECT ROUND(AVG(r2.marks), 1)::float8 AS avg_marks, MAX(r2.marks)::float8 AS max_marks
		    FROM results r2 JOIN enrollments e2 ON e2.id = r2.enrollment_id
		    WHERE r2.exam_id = r.exam_id AND r2.subject_id = r.subject_id
		      AND e2.class_level = en.class_level AND e2.session_year = en.session_year) c ON TRUE
		WHERE en.student_id = $1
		ORDER BY r.exam_id, cs.display_order NULLS LAST, s.name`, studentID)
	if err != nil {
		return nil, err
	}
	defer lines.Close()
	for lines.Next() {
		var examID int64
		var sr models.SubjectResult
		if err := lines.Scan(&examID, &sr.SubjectID, &sr.SubjectCode, &sr.Subject, &sr.Marks, &sr.FullMarks,
			&sr.Percentage, &sr.Grade, &sr.GradePoint, &sr.ClassAvg, &sr.ClassHigh); err != nil {
			return nil, err
		}
		if i, ok := idx[examID]; ok {
			list[i].Subjects = append(list[i].Subjects, sr)
		}
	}
	return list, lines.Err()
}

func (r *StudentRepo) Achievements(ctx context.Context, studentID int64) ([]map[string]any, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT id, title, category, year, description, is_demo FROM achievements
		WHERE student_id = $1 ORDER BY year DESC NULLS LAST, id DESC`, studentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return ScanMaps(rows, nil)
}
