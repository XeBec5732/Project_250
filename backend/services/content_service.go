package services

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/stjoseph-khulna/school-website/backend/models"
	"github.com/stjoseph-khulna/school-website/backend/repositories"
	"github.com/stjoseph-khulna/school-website/backend/utils"
)

// ---------------- Notices ----------------

type NoticeService struct{ Repo *repositories.NoticeRepo }

// ValidateNotice cleans the input and resolves the publish time.
// The admin form sends "YYYY-MM-DDTHH:MM" in Bangladesh time (UTC+6).
func ValidateNotice(in *models.NoticeInput) (time.Time, error) {
	errs := map[string]string{}
	in.Title = strings.Join(strings.Fields(utils.Clean(in.Title)), " ")
	in.Description = utils.Clean(in.Description)
	in.AttachmentURL = utils.Clean(in.AttachmentURL)
	in.AttachmentName = utils.Clean(in.AttachmentName)
	if in.Status == "" {
		in.Status = "published"
	}
	if in.Title == "" {
		errs["title"] = "Title is required."
	} else if utils.TooLong(in.Title, 200) {
		errs["title"] = "At most 200 characters."
	}
	if !slices.Contains(models.NoticeCategories, in.Category) {
		errs["category"] = "Please choose a category."
	}
	if utils.TooLong(in.Description, 20000) {
		errs["description"] = "Description is too long."
	}
	if !utils.IsSafeURL(in.AttachmentURL) || utils.TooLong(in.AttachmentURL, 300) {
		errs["attachment_url"] = "Invalid attachment URL."
	}
	if utils.TooLong(in.AttachmentName, 200) {
		errs["attachment_name"] = "Too long."
	}
	if in.Status != "draft" && in.Status != "published" {
		errs["status"] = "Status must be draft or published."
	}
	publishAt := time.Now()
	if s := strings.TrimSpace(in.PublishAt); s != "" {
		var err error
		if publishAt, err = time.Parse(time.RFC3339, s); err != nil {
			dhaka := time.FixedZone("Asia/Dhaka", 6*3600)
			if publishAt, err = time.ParseInLocation("2006-01-02T15:04", s, dhaka); err != nil {
				errs["publish_at"] = "Invalid date/time."
			}
		}
	}
	if len(errs) > 0 {
		return time.Time{}, utils.ValidationError(errs)
	}
	return publishAt, nil
}

func (s *NoticeService) Create(ctx context.Context, in models.NoticeInput, adminID int64) (int64, error) {
	at, err := ValidateNotice(&in)
	if err != nil {
		return 0, err
	}
	return s.Repo.Create(ctx, in, at, adminID)
}

func (s *NoticeService) Update(ctx context.Context, id int64, in models.NoticeInput) error {
	at, err := ValidateNotice(&in)
	if err != nil {
		return err
	}
	return s.Repo.Update(ctx, id, in, at)
}

// ---------------- Admissions ----------------

type AdmissionService struct{ Repo *repositories.AdmissionRepo }

func ValidateAdmission(in *models.AdmissionInput) error {
	errs := map[string]string{}
	single := func(s string) string { return strings.Join(strings.Fields(utils.Clean(s)), " ") }
	in.ApplicantName = single(in.ApplicantName)
	in.ClassApplying = single(in.ClassApplying)
	in.GuardianName = single(in.GuardianName)
	in.Email = strings.ToLower(single(in.Email))
	in.PreviousInstitution = single(in.PreviousInstitution)
	in.Message = utils.Clean(in.Message)

	if len([]rune(in.ApplicantName)) < 3 || utils.TooLong(in.ApplicantName, 120) {
		errs["applicant_name"] = "Enter the applicant's full name (3–120 characters)."
	}
	if in.ClassApplying == "" || utils.TooLong(in.ClassApplying, 40) {
		errs["class_applying"] = "Select the class you are applying for."
	}
	if len([]rune(in.GuardianName)) < 3 || utils.TooLong(in.GuardianName, 120) {
		errs["guardian_name"] = "Enter the guardian's full name."
	}
	phone, ok := utils.NormalizePhone(in.GuardianPhone)
	if !ok {
		errs["guardian_phone"] = "Enter a valid Bangladeshi mobile number, e.g. 01712345678."
	}
	in.GuardianPhone = phone
	if in.Email != "" && !utils.IsEmail(in.Email) {
		errs["email"] = "Enter a valid email address or leave it empty."
	}
	if utils.TooLong(in.PreviousInstitution, 200) {
		errs["previous_institution"] = "At most 200 characters."
	}
	if utils.TooLong(in.Message, 2000) {
		errs["message"] = "At most 2000 characters."
	}
	if len(errs) > 0 {
		return utils.ValidationError(errs)
	}
	return nil
}

// Submit validates and stores a public application, returning its reference number.
func (s *AdmissionService) Submit(ctx context.Context, in models.AdmissionInput, ip string) (string, error) {
	if in.Website != "" { // honeypot filled → bot; pretend success
		return "SJ-" + strings.ToUpper(utils.RandomToken(4)), nil
	}
	if err := ValidateAdmission(&in); err != nil {
		return "", err
	}
	ipHash := utils.HashString(ip)
	if n, err := s.Repo.CountRecentFromIP(ctx, ipHash); err != nil {
		return "", err
	} else if n >= 5 {
		return "", utils.NewError(429, "Too many applications from this network. Please try again later.")
	}
	for attempt := 0; attempt < 3; attempt++ {
		ref := fmt.Sprintf("SJ-%d-%s", time.Now().Year(), strings.ToUpper(utils.RandomToken(3)))
		_, err := s.Repo.Create(ctx, ref, in, ipHash)
		if err == nil {
			return ref, nil
		}
		if apiErr, ok := err.(*utils.APIError); !ok || apiErr.Status != 409 {
			return "", err
		}
	}
	return "", fmt.Errorf("could not allocate reference number")
}

func (s *AdmissionService) UpdateStatus(ctx context.Context, id int64, in models.AdmissionStatusInput, adminID int64) error {
	if !slices.Contains(models.AdmissionStatuses, in.Status) {
		return utils.ValidationError(map[string]string{"status": "Invalid status."})
	}
	in.AdminNote = utils.Clean(in.AdminNote)
	if utils.TooLong(in.AdminNote, 2000) {
		return utils.ValidationError(map[string]string{"admin_note": "At most 2000 characters."})
	}
	return s.Repo.UpdateStatus(ctx, id, in.Status, in.AdminNote, adminID)
}

// ---------------- Visitors ----------------

type VisitorService struct{ Repo *repositories.VisitorRepo }

// Track registers a visit only when the browser has no live session cookie.
// visitorKey identifies the browser for ~1 year (unique visitors);
// sessionKey expires after 30 minutes of inactivity (one "visit").
func (s *VisitorService) Track(ctx context.Context, visitorKey, sessionKey, ip, ua, path string, sessionAlive bool) (models.VisitorStats, error) {
	counted := false
	if !sessionAlive {
		if len(ua) > 300 {
			ua = ua[:300]
		}
		if len(path) > 200 || !strings.HasPrefix(path, "/") {
			path = "/"
		}
		var err error
		counted, err = s.Repo.InsertSession(ctx, visitorKey, sessionKey, utils.HashString(ip), ua, path)
		if err != nil {
			return models.VisitorStats{}, err
		}
	}
	st, err := s.Repo.Stats(ctx)
	st.Counted = counted
	return st, err
}
