// Package models defines the data structures exchanged between layers.
package models

import "time"

type Admin struct {
	ID           int64      `json:"id"`
	Username     string     `json:"username"`
	FullName     string     `json:"full_name"`
	Role         string     `json:"role"`
	IsActive     bool       `json:"is_active"`
	LastLoginAt  *time.Time `json:"last_login_at"`
	CreatedAt    time.Time  `json:"created_at"`
	PasswordHash string     `json:"-"`
}

func (a *Admin) IsSuperAdmin() bool { return a != nil && a.Role == "superadmin" }

type Notice struct {
	ID             int64     `json:"id"`
	Title          string    `json:"title"`
	Category       string    `json:"category"`
	Description    string    `json:"description"`
	AttachmentURL  string    `json:"attachment_url"`
	AttachmentName string    `json:"attachment_name"`
	IsPinned       bool      `json:"is_pinned"`
	IsImportant    bool      `json:"is_important"`
	Status         string    `json:"status"`
	PublishAt      time.Time `json:"publish_at"`
	IsScheduled    bool      `json:"is_scheduled"`
	CreatedBy      *int64    `json:"created_by"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// NoticeInput is what the admin form sends.
type NoticeInput struct {
	Title          string `json:"title"`
	Category       string `json:"category"`
	Description    string `json:"description"`
	AttachmentURL  string `json:"attachment_url"`
	AttachmentName string `json:"attachment_name"`
	IsPinned       bool   `json:"is_pinned"`
	IsImportant    bool   `json:"is_important"`
	Status         string `json:"status"`
	PublishAt      string `json:"publish_at"` // RFC3339 or "YYYY-MM-DDTHH:MM" (local form value); empty = now
}

type NoticeFilter struct {
	Search   string
	Category string
	Pinned   *bool
	Public   bool // only published + publish_at <= now
	Limit    int
	Offset   int
}

var NoticeCategories = []string{"academic", "examination", "admission", "events", "holidays", "general"}

type AdmissionApplication struct {
	ID                  int64      `json:"id"`
	ReferenceNo         string     `json:"reference_no"`
	ApplicantName       string     `json:"applicant_name"`
	ClassApplying       string     `json:"class_applying"`
	GuardianName        string     `json:"guardian_name"`
	GuardianPhone       string     `json:"guardian_phone"`
	Email               string     `json:"email"`
	PreviousInstitution string     `json:"previous_institution"`
	Message             string     `json:"message"`
	Status              string     `json:"status"`
	AdminNote           string     `json:"admin_note"`
	ReviewedBy          *int64     `json:"reviewed_by"`
	ReviewedByName      string     `json:"reviewed_by_name"`
	ReviewedAt          *time.Time `json:"reviewed_at"`
	CreatedAt           time.Time  `json:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at"`
}

type AdmissionInput struct {
	ApplicantName       string `json:"applicant_name"`
	ClassApplying       string `json:"class_applying"`
	GuardianName        string `json:"guardian_name"`
	GuardianPhone       string `json:"guardian_phone"`
	Email               string `json:"email"`
	PreviousInstitution string `json:"previous_institution"`
	Message             string `json:"message"`
	Website             string `json:"website"` // honeypot: real users never fill this
}

type AdmissionStatusInput struct {
	Status    string `json:"status"`
	AdminNote string `json:"admin_note"`
}

var AdmissionStatuses = []string{"pending", "reviewing", "accepted", "rejected", "waitlisted"}

type VisitorStats struct {
	TotalVisits    int64 `json:"total_visits"`
	UniqueVisitors int64 `json:"unique_visitors"`
	Today          int64 `json:"today"`
	Last30Days     int64 `json:"last_30_days"`
	Counted        bool  `json:"counted"` // true if this request registered a new session
}

type DailyCount struct {
	Day   string `json:"day"`
	Count int64  `json:"count"`
}

type DashboardStats struct {
	Visitors          VisitorStats           `json:"visitors"`
	VisitsByDay       []DailyCount           `json:"visits_by_day"`
	Teachers          int64                  `json:"teachers"`
	Students          int64                  `json:"students"`
	TeacherAccounts   int64                  `json:"teacher_accounts"`
	Alumni            int64                  `json:"alumni"`
	PublishedNotices  int64                  `json:"published_notices"`
	ScheduledNotices  int64                  `json:"scheduled_notices"`
	Activities        int64                  `json:"activities"`
	SportsEvents      int64                  `json:"sports_events"`
	Achievements      int64                  `json:"achievements"`
	GalleryImages     int64                  `json:"gallery_images"`
	PendingAdmissions int64                  `json:"pending_admissions"`
	TotalAdmissions   int64                  `json:"total_admissions"`
	DemoRecords       int64                  `json:"demo_records"`
	RecentAdmissions  []AdmissionApplication `json:"recent_admissions"`
}
