package repositories

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/stjoseph-khulna/school-website/backend/models"
	"github.com/stjoseph-khulna/school-website/backend/utils"
)

type NoticeRepo struct{ DB *sql.DB }

const noticeCols = `id, title, category, description, attachment_url, attachment_name,
	is_pinned, is_important, status, publish_at, (publish_at > NOW()) AS is_scheduled,
	created_by, created_at, updated_at`

func scanNotice(sc interface{ Scan(...any) error }, n *models.Notice) error {
	return sc.Scan(&n.ID, &n.Title, &n.Category, &n.Description, &n.AttachmentURL, &n.AttachmentName,
		&n.IsPinned, &n.IsImportant, &n.Status, &n.PublishAt, &n.IsScheduled,
		&n.CreatedBy, &n.CreatedAt, &n.UpdatedAt)
}

func (r *NoticeRepo) List(ctx context.Context, f models.NoticeFilter) ([]models.Notice, int64, error) {
	var where []string
	var args []any
	if f.Public {
		where = append(where, "status = 'published' AND publish_at <= NOW()")
	}
	if f.Search != "" {
		args = append(args, "%"+EscapeLike(f.Search)+"%")
		where = append(where, fmt.Sprintf("(title ILIKE $%d OR description ILIKE $%d)", len(args), len(args)))
	}
	if f.Category != "" {
		args = append(args, f.Category)
		where = append(where, fmt.Sprintf("category = $%d", len(args)))
	}
	if f.Pinned != nil {
		args = append(args, *f.Pinned)
		where = append(where, fmt.Sprintf("is_pinned = $%d", len(args)))
	}
	w := ""
	if len(where) > 0 {
		w = " WHERE " + strings.Join(where, " AND ")
	}

	var total int64
	if err := r.DB.QueryRowContext(ctx, "SELECT COUNT(*) FROM notices"+w, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	args = append(args, f.Limit, f.Offset)
	q := "SELECT " + noticeCols + " FROM notices" + w +
		fmt.Sprintf(" ORDER BY is_pinned DESC, publish_at DESC, id DESC LIMIT $%d OFFSET $%d", len(args)-1, len(args))
	rows, err := r.DB.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	list := []models.Notice{}
	for rows.Next() {
		var n models.Notice
		if err := scanNotice(rows, &n); err != nil {
			return nil, 0, err
		}
		list = append(list, n)
	}
	return list, total, rows.Err()
}

func (r *NoticeRepo) Get(ctx context.Context, id int64, public bool) (*models.Notice, error) {
	q := "SELECT " + noticeCols + " FROM notices WHERE id = $1"
	if public {
		q += " AND status = 'published' AND publish_at <= NOW()"
	}
	var n models.Notice
	if err := scanNotice(r.DB.QueryRowContext(ctx, q, id), &n); err != nil {
		return nil, utils.TranslateDBError(err)
	}
	return &n, nil
}

func (r *NoticeRepo) Create(ctx context.Context, in models.NoticeInput, publishAt time.Time, adminID int64) (int64, error) {
	var id int64
	err := r.DB.QueryRowContext(ctx, `
		INSERT INTO notices (title, category, description, attachment_url, attachment_name,
		                     is_pinned, is_important, status, publish_at, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) RETURNING id`,
		in.Title, in.Category, in.Description, in.AttachmentURL, in.AttachmentName,
		in.IsPinned, in.IsImportant, in.Status, publishAt, adminID).Scan(&id)
	return id, utils.TranslateDBError(err)
}

func (r *NoticeRepo) Update(ctx context.Context, id int64, in models.NoticeInput, publishAt time.Time) error {
	res, err := r.DB.ExecContext(ctx, `
		UPDATE notices SET title = $1, category = $2, description = $3, attachment_url = $4,
		       attachment_name = $5, is_pinned = $6, is_important = $7, status = $8, publish_at = $9
		WHERE id = $10`,
		in.Title, in.Category, in.Description, in.AttachmentURL, in.AttachmentName,
		in.IsPinned, in.IsImportant, in.Status, publishAt, id)
	if err != nil {
		return utils.TranslateDBError(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return utils.ErrNotFound
	}
	return nil
}

func (r *NoticeRepo) SetPinned(ctx context.Context, id int64, pinned bool) error {
	res, err := r.DB.ExecContext(ctx, `UPDATE notices SET is_pinned = $1 WHERE id = $2`, pinned, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return utils.ErrNotFound
	}
	return nil
}

func (r *NoticeRepo) Delete(ctx context.Context, id int64) error {
	res, err := r.DB.ExecContext(ctx, `DELETE FROM notices WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return utils.ErrNotFound
	}
	return nil
}
