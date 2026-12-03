package repositories

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/stjoseph-khulna/school-website/backend/models"
	"github.com/stjoseph-khulna/school-website/backend/utils"
)

type AdmissionRepo struct{ DB *sql.DB }

const admissionCols = `a.id, a.reference_no, a.applicant_name, a.class_applying, a.guardian_name,
	a.guardian_phone, a.email, a.previous_institution, a.message, a.status, a.admin_note,
	a.reviewed_by, COALESCE(ad.full_name, ''), a.reviewed_at, a.created_at, a.updated_at`

func scanAdmission(sc interface{ Scan(...any) error }, a *models.AdmissionApplication) error {
	return sc.Scan(&a.ID, &a.ReferenceNo, &a.ApplicantName, &a.ClassApplying, &a.GuardianName,
		&a.GuardianPhone, &a.Email, &a.PreviousInstitution, &a.Message, &a.Status, &a.AdminNote,
		&a.ReviewedBy, &a.ReviewedByName, &a.ReviewedAt, &a.CreatedAt, &a.UpdatedAt)
}

func (r *AdmissionRepo) Create(ctx context.Context, ref string, in models.AdmissionInput, ipHash string) (int64, error) {
	var id int64
	err := r.DB.QueryRowContext(ctx, `
		INSERT INTO admission_applications (reference_no, applicant_name, class_applying, guardian_name,
		       guardian_phone, email, previous_institution, message, ip_hash)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING id`,
		ref, in.ApplicantName, in.ClassApplying, in.GuardianName, in.GuardianPhone,
		in.Email, in.PreviousInstitution, in.Message, ipHash).Scan(&id)
	return id, utils.TranslateDBError(err)
}

func (r *AdmissionRepo) List(ctx context.Context, status, search string, limit, offset int) ([]models.AdmissionApplication, int64, error) {
	var where []string
	var args []any
	if status != "" {
		args = append(args, status)
		where = append(where, fmt.Sprintf("a.status = $%d", len(args)))
	}
	if search != "" {
		args = append(args, "%"+EscapeLike(search)+"%")
		n := len(args)
		where = append(where, fmt.Sprintf("(a.applicant_name ILIKE $%d OR a.guardian_name ILIKE $%d OR a.reference_no ILIKE $%d OR a.guardian_phone ILIKE $%d)", n, n, n, n))
	}
	w := ""
	if len(where) > 0 {
		w = " WHERE " + strings.Join(where, " AND ")
	}
	var total int64
	if err := r.DB.QueryRowContext(ctx, "SELECT COUNT(*) FROM admission_applications a"+w, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	args = append(args, limit, offset)
	q := "SELECT " + admissionCols + " FROM admission_applications a LEFT JOIN admins ad ON ad.id = a.reviewed_by" + w +
		fmt.Sprintf(" ORDER BY a.created_at DESC LIMIT $%d OFFSET $%d", len(args)-1, len(args))
	rows, err := r.DB.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	list := []models.AdmissionApplication{}
	for rows.Next() {
		var a models.AdmissionApplication
		if err := scanAdmission(rows, &a); err != nil {
			return nil, 0, err
		}
		list = append(list, a)
	}
	return list, total, rows.Err()
}

func (r *AdmissionRepo) Get(ctx context.Context, id int64) (*models.AdmissionApplication, error) {
	var a models.AdmissionApplication
	err := scanAdmission(r.DB.QueryRowContext(ctx,
		"SELECT "+admissionCols+" FROM admission_applications a LEFT JOIN admins ad ON ad.id = a.reviewed_by WHERE a.id = $1", id), &a)
	if err != nil {
		return nil, utils.TranslateDBError(err)
	}
	return &a, nil
}

func (r *AdmissionRepo) UpdateStatus(ctx context.Context, id int64, status, note string, adminID int64) error {
	res, err := r.DB.ExecContext(ctx, `
		UPDATE admission_applications
		SET status = $1, admin_note = $2, reviewed_by = $3, reviewed_at = NOW()
		WHERE id = $4`, status, note, adminID, id)
	if err != nil {
		return utils.TranslateDBError(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return utils.ErrNotFound
	}
	return nil
}

func (r *AdmissionRepo) Delete(ctx context.Context, id int64) error {
	res, err := r.DB.ExecContext(ctx, `DELETE FROM admission_applications WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return utils.ErrNotFound
	}
	return nil
}

// CountRecentFromIP supports simple abuse protection on the public form.
func (r *AdmissionRepo) CountRecentFromIP(ctx context.Context, ipHash string) (int64, error) {
	var n int64
	err := r.DB.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM admission_applications
		WHERE ip_hash = $1 AND created_at > NOW() - INTERVAL '1 hour'`, ipHash).Scan(&n)
	return n, err
}
