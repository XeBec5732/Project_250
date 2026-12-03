package repositories

import (
	"context"
	"database/sql"
	"time"

	"github.com/stjoseph-khulna/school-website/backend/models"
	"github.com/stjoseph-khulna/school-website/backend/utils"
)

type AdminRepo struct{ DB *sql.DB }

const adminCols = `id, username, full_name, role, is_active, last_login_at, created_at, password_hash`

func scanAdmin(sc interface{ Scan(...any) error }, a *models.Admin) error {
	return sc.Scan(&a.ID, &a.Username, &a.FullName, &a.Role, &a.IsActive, &a.LastLoginAt, &a.CreatedAt, &a.PasswordHash)
}

func (r *AdminRepo) Count(ctx context.Context) (int64, error) {
	var n int64
	err := r.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM admins`).Scan(&n)
	return n, err
}

func (r *AdminRepo) GetByUsername(ctx context.Context, username string) (*models.Admin, error) {
	var a models.Admin
	err := scanAdmin(r.DB.QueryRowContext(ctx, "SELECT "+adminCols+" FROM admins WHERE LOWER(username) = LOWER($1)", username), &a)
	if err != nil {
		return nil, utils.TranslateDBError(err)
	}
	return &a, nil
}

func (r *AdminRepo) GetByID(ctx context.Context, id int64) (*models.Admin, error) {
	var a models.Admin
	err := scanAdmin(r.DB.QueryRowContext(ctx, "SELECT "+adminCols+" FROM admins WHERE id = $1", id), &a)
	if err != nil {
		return nil, utils.TranslateDBError(err)
	}
	return &a, nil
}

func (r *AdminRepo) List(ctx context.Context) ([]models.Admin, error) {
	rows, err := r.DB.QueryContext(ctx, "SELECT "+adminCols+" FROM admins ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []models.Admin{}
	for rows.Next() {
		var a models.Admin
		if err := scanAdmin(rows, &a); err != nil {
			return nil, err
		}
		list = append(list, a)
	}
	return list, rows.Err()
}

func (r *AdminRepo) Create(ctx context.Context, username, fullName, hash, role string) (int64, error) {
	var id int64
	err := r.DB.QueryRowContext(ctx,
		`INSERT INTO admins (username, full_name, password_hash, role) VALUES ($1, $2, $3, $4) RETURNING id`,
		username, fullName, hash, role).Scan(&id)
	return id, utils.TranslateDBError(err)
}

func (r *AdminRepo) SetActive(ctx context.Context, id int64, active bool) error {
	res, err := r.DB.ExecContext(ctx, `UPDATE admins SET is_active = $1 WHERE id = $2`, active, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return utils.ErrNotFound
	}
	return nil
}

func (r *AdminRepo) Delete(ctx context.Context, id int64) error {
	res, err := r.DB.ExecContext(ctx, `DELETE FROM admins WHERE id = $1`, id)
	if err != nil {
		return utils.TranslateDBError(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return utils.ErrNotFound
	}
	return nil
}

// UpdatePassword changes the hash and revokes all of the admin's sessions in one transaction.
func (r *AdminRepo) UpdatePassword(ctx context.Context, id int64, hash string) error {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `UPDATE admins SET password_hash = $1 WHERE id = $2`, hash, id); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM admin_sessions WHERE admin_id = $1`, id); err != nil {
		return err
	}
	return tx.Commit()
}

// ---- sessions ----

func (r *AdminRepo) CreateSession(ctx context.Context, adminID int64, tokenHash, ipHash, ua string, expires time.Time) error {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO admin_sessions (admin_id, token_hash, ip_hash, user_agent, expires_at) VALUES ($1, $2, $3, $4, $5)`,
		adminID, tokenHash, ipHash, ua, expires); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE admins SET last_login_at = NOW() WHERE id = $1`, adminID); err != nil {
		return err
	}
	return tx.Commit()
}

// AdminBySession returns the active admin owning a non-expired session.
func (r *AdminRepo) AdminBySession(ctx context.Context, tokenHash string) (*models.Admin, error) {
	var a models.Admin
	err := scanAdmin(r.DB.QueryRowContext(ctx, `
		SELECT a.id, a.username, a.full_name, a.role, a.is_active, a.last_login_at, a.created_at, a.password_hash
		FROM admin_sessions s JOIN admins a ON a.id = s.admin_id
		WHERE s.token_hash = $1 AND s.expires_at > NOW() AND a.is_active = TRUE`, tokenHash), &a)
	if err != nil {
		return nil, utils.TranslateDBError(err)
	}
	return &a, nil
}

func (r *AdminRepo) DeleteSession(ctx context.Context, tokenHash string) error {
	_, err := r.DB.ExecContext(ctx, `DELETE FROM admin_sessions WHERE token_hash = $1`, tokenHash)
	return err
}

func (r *AdminRepo) DeleteExpiredSessions(ctx context.Context) (int64, error) {
	res, err := r.DB.ExecContext(ctx, `DELETE FROM admin_sessions WHERE expires_at <= NOW()`)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
