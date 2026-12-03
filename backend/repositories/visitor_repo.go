package repositories

import (
	"context"
	"database/sql"

	"github.com/stjoseph-khulna/school-website/backend/models"
)

type VisitorRepo struct{ DB *sql.DB }

// InsertSession records one visitor session. The UNIQUE(session_key)
// constraint plus ON CONFLICT makes concurrent duplicate requests harmless.
// Returns true if a new row was written.
func (r *VisitorRepo) InsertSession(ctx context.Context, visitorKey, sessionKey, ipHash, ua, path string) (bool, error) {
	res, err := r.DB.ExecContext(ctx, `
		INSERT INTO visitors (visitor_key, session_key, ip_hash, user_agent, landing_path)
		VALUES ($1::uuid, $2::uuid, $3, $4, $5)
		ON CONFLICT (session_key) DO NOTHING`, visitorKey, sessionKey, ipHash, ua, path)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func (r *VisitorRepo) Stats(ctx context.Context) (models.VisitorStats, error) {
	var s models.VisitorStats
	err := r.DB.QueryRowContext(ctx, `
		SELECT COUNT(*),
		       COUNT(DISTINCT visitor_key),
		       COUNT(*) FILTER (WHERE created_at >= date_trunc('day', NOW())),
		       COUNT(*) FILTER (WHERE created_at >= NOW() - INTERVAL '30 days')
		FROM visitors`).Scan(&s.TotalVisits, &s.UniqueVisitors, &s.Today, &s.Last30Days)
	return s, err
}

// ByDay returns visit counts for the last n days (including days with zero visits).
func (r *VisitorRepo) ByDay(ctx context.Context, days int) ([]models.DailyCount, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT to_char(d.day, 'YYYY-MM-DD'), COUNT(v.id)
		FROM generate_series(date_trunc('day', NOW()) - ($1::int - 1) * INTERVAL '1 day',
		                     date_trunc('day', NOW()), INTERVAL '1 day') AS d(day)
		LEFT JOIN visitors v ON v.created_at >= d.day AND v.created_at < d.day + INTERVAL '1 day'
		GROUP BY d.day ORDER BY d.day`, days)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.DailyCount{}
	for rows.Next() {
		var c models.DailyCount
		if err := rows.Scan(&c.Day, &c.Count); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}
