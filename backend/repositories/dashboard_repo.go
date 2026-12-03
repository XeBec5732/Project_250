package repositories

import (
	"context"
	"database/sql"

	"github.com/stjoseph-khulna/school-website/backend/models"
)

type DashboardRepo struct{ DB *sql.DB }

// Counts gathers all dashboard numbers in a single round trip.
func (r *DashboardRepo) Counts(ctx context.Context, s *models.DashboardStats) error {
	return r.DB.QueryRowContext(ctx, `
		SELECT
		  (SELECT COUNT(*) FROM teachers WHERE is_active),
		  (SELECT COUNT(*) FROM notices WHERE status = 'published' AND publish_at <= NOW()),
		  (SELECT COUNT(*) FROM notices WHERE status = 'published' AND publish_at > NOW()),
		  (SELECT COUNT(*) FROM activities),
		  (SELECT COUNT(*) FROM sports_events),
		  (SELECT COUNT(*) FROM achievements),
		  (SELECT COUNT(*) FROM gallery),
		  (SELECT COUNT(*) FROM admission_applications WHERE status = 'pending'),
		  (SELECT COUNT(*) FROM admission_applications),
		  (SELECT (SELECT COUNT(*) FROM teachers WHERE is_demo) + (SELECT COUNT(*) FROM administration WHERE is_demo)
		        + (SELECT COUNT(*) FROM activities WHERE is_demo) + (SELECT COUNT(*) FROM sports_events WHERE is_demo)
		        + (SELECT COUNT(*) FROM achievements WHERE is_demo) + (SELECT COUNT(*) FROM students WHERE is_demo)
		        + (SELECT COUNT(*) FROM alumni WHERE is_demo)),
		  (SELECT COUNT(*) FROM students WHERE is_active),
		  (SELECT COUNT(*) FROM teacher_accounts),
		  (SELECT COUNT(*) FROM alumni)
	`).Scan(&s.Teachers, &s.PublishedNotices, &s.ScheduledNotices, &s.Activities, &s.SportsEvents,
		&s.Achievements, &s.GalleryImages, &s.PendingAdmissions, &s.TotalAdmissions, &s.DemoRecords,
		&s.Students, &s.TeacherAccounts, &s.Alumni)
}
