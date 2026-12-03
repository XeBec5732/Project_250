package repositories

import (
	"context"
	"database/sql"
	"time"

	"github.com/stjoseph-khulna/school-website/backend/models"
	"github.com/stjoseph-khulna/school-website/backend/utils"
)

// PortalRepo stores teacher login accounts and teacher/student sessions.
type PortalRepo struct{ DB *sql.DB }

const teacherAccountCols = `ta.id, ta.teacher_id, ta.username, t.full_name, t.designation, t.subject,
	ta.is_active, ta.last_login_at, ta.password_hash <> '', ta.password_hash`

func scanTeacherAccount(sc interface{ Scan(...any) error }, a *models.TeacherAccount) error {
	return sc.Scan(&a.ID, &a.TeacherID, &a.Username, &a.FullName, &a.Designation, &a.Subject,
		&a.IsActive, &a.LastLoginAt, &a.HasPassword, &a.PasswordHash)
}

func (r *PortalRepo) TeacherByUsername(ctx context.Context, username string) (*models.TeacherAccount, error) {
	var a models.TeacherAccount
	err := scanTeacherAccount(r.DB.QueryRowContext(ctx, "SELECT "+teacherAccountCols+
		" FROM teacher_accounts ta JOIN teachers t ON t.id = ta.teacher_id WHERE LOWER(ta.username) = LOWER($1)", username), &a)
	return &a, utils.TranslateDBError(err)
}

func (r *PortalRepo) TeacherAccount(ctx context.Context, id int64) (*models.TeacherAccount, error) {
	var a models.TeacherAccount
	err := scanTeacherAccount(r.DB.QueryRowContext(ctx, "SELECT "+teacherAccountCols+
		" FROM teacher_accounts ta JOIN teachers t ON t.id = ta.teacher_id WHERE ta.id = $1", id), &a)
	return &a, utils.TranslateDBError(err)
}

func (r *PortalRepo) ListTeacherAccounts(ctx context.Context) ([]models.TeacherAccount, error) {
	rows, err := r.DB.QueryContext(ctx, "SELECT "+teacherAccountCols+
		" FROM teacher_accounts ta JOIN teachers t ON t.id = ta.teacher_id ORDER BY t.display_order, t.full_name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.TeacherAccount{}
	for rows.Next() {
		var a models.TeacherAccount
		if err := scanTeacherAccount(rows, &a); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (r *PortalRepo) CreateTeacherAccount(ctx context.Context, teacherID int64, username, hash string) (int64, error) {
	var id int64
	err := r.DB.QueryRowContext(ctx,
		`INSERT INTO teacher_accounts (teacher_id, username, password_hash) VALUES ($1, $2, $3) RETURNING id`,
		teacherID, username, hash).Scan(&id)
	return id, utils.TranslateDBError(err)
}

func (r *PortalRepo) SetTeacherActive(ctx context.Context, id int64, active bool) error {
	return expectOne(r.DB.ExecContext(ctx, `UPDATE teacher_accounts SET is_active = $1 WHERE id = $2`, active, id))
}

// SetTeacherPassword changes the hash and revokes the teacher's sessions atomically.
func (r *PortalRepo) SetTeacherPassword(ctx context.Context, id int64, hash string) error {
	return withTx(ctx, r.DB, func(tx *sql.Tx) error {
		if err := expectOne(tx.ExecContext(ctx, `UPDATE teacher_accounts SET password_hash = $1 WHERE id = $2`, hash, id)); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `DELETE FROM portal_sessions WHERE teacher_account_id = $1`, id)
		return err
	})
}

func (r *PortalRepo) DeleteTeacherAccount(ctx context.Context, id int64) error {
	return expectOne(r.DB.ExecContext(ctx, `DELETE FROM teacher_accounts WHERE id = $1`, id))
}

// ---- sessions ----

func (r *PortalRepo) CreateSession(ctx context.Context, teacherAccountID, studentID *int64, tokenHash string, expires time.Time) error {
	return withTx(ctx, r.DB, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO portal_sessions (teacher_account_id, student_id, token_hash, expires_at) VALUES ($1, $2, $3, $4)`,
			teacherAccountID, studentID, tokenHash, expires); err != nil {
			return err
		}
		if teacherAccountID != nil {
			_, err := tx.ExecContext(ctx, `UPDATE teacher_accounts SET last_login_at = NOW() WHERE id = $1`, *teacherAccountID)
			return err
		}
		_, err := tx.ExecContext(ctx, `UPDATE students SET last_login_at = NOW() WHERE id = $1`, *studentID)
		return err
	})
}

func (r *PortalRepo) TeacherBySession(ctx context.Context, tokenHash string) (*models.TeacherAccount, error) {
	var a models.TeacherAccount
	err := scanTeacherAccount(r.DB.QueryRowContext(ctx, "SELECT "+teacherAccountCols+`
		FROM portal_sessions s
		JOIN teacher_accounts ta ON ta.id = s.teacher_account_id
		JOIN teachers t ON t.id = ta.teacher_id
		WHERE s.token_hash = $1 AND s.expires_at > NOW() AND ta.is_active`, tokenHash), &a)
	return &a, utils.TranslateDBError(err)
}

// StudentIDBySession returns the student owning a live session.
func (r *PortalRepo) StudentIDBySession(ctx context.Context, tokenHash string) (int64, error) {
	var id int64
	err := r.DB.QueryRowContext(ctx, `
		SELECT st.id FROM portal_sessions s JOIN students st ON st.id = s.student_id
		WHERE s.token_hash = $1 AND s.expires_at > NOW() AND st.is_active`, tokenHash).Scan(&id)
	return id, utils.TranslateDBError(err)
}

func (r *PortalRepo) DeleteSession(ctx context.Context, tokenHash string) error {
	_, err := r.DB.ExecContext(ctx, `DELETE FROM portal_sessions WHERE token_hash = $1`, tokenHash)
	return err
}

func (r *PortalRepo) DeleteExpired(ctx context.Context) error {
	_, err := r.DB.ExecContext(ctx, `DELETE FROM portal_sessions WHERE expires_at <= NOW()`)
	return err
}

// SetDemoPasswords gives demo accounts that have no password yet a known demo
// password (one bcrypt hash computed in Go, reused for all of them).
func (r *PortalRepo) SetDemoPasswords(ctx context.Context, studentHash, teacherHash string) (int64, int64, error) {
	res, err := r.DB.ExecContext(ctx, `UPDATE students SET password_hash = $1 WHERE password_hash = '' AND is_demo`, studentHash)
	if err != nil {
		return 0, 0, err
	}
	s, _ := res.RowsAffected()
	res, err = r.DB.ExecContext(ctx, `
		UPDATE teacher_accounts ta SET password_hash = $1
		FROM teachers t WHERE t.id = ta.teacher_id AND t.is_demo AND ta.password_hash = ''`, teacherHash)
	if err != nil {
		return s, 0, err
	}
	t, _ := res.RowsAffected()
	return s, t, nil
}

// ---- small shared helpers ----

func expectOne(res sql.Result, err error) error {
	if err != nil {
		return utils.TranslateDBError(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return utils.ErrNotFound
	}
	return nil
}

func withTx(ctx context.Context, db *sql.DB, fn func(*sql.Tx) error) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}
