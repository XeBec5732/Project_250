package services

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/stjoseph-khulna/school-website/backend/models"
	"github.com/stjoseph-khulna/school-website/backend/repositories"
	"github.com/stjoseph-khulna/school-website/backend/utils"
)

// PortalService handles teacher and student logins (admins use AuthService).
type PortalService struct {
	Portal     *repositories.PortalRepo
	Students   *repositories.StudentRepo
	SessionTTL time.Duration
	Session    func() int // current academic session
}

func checkPassword(hash, pw string) bool {
	if hash == "" {
		bcrypt.CompareHashAndPassword(dummyHash, []byte(pw)) // keep timing similar
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(pw)) == nil
}

func (s *PortalService) newSession(ctx context.Context, teacherID, studentID *int64) (string, error) {
	token := utils.RandomToken(32)
	return token, s.Portal.CreateSession(ctx, teacherID, studentID, utils.HashString(token), time.Now().Add(s.SessionTTL))
}

func (s *PortalService) TeacherLogin(ctx context.Context, username, password string) (string, *models.TeacherAccount, error) {
	username = strings.TrimSpace(username)
	acc, err := s.Portal.TeacherByUsername(ctx, username)
	if errors.Is(err, utils.ErrNotFound) {
		checkPassword("", password)
		return "", nil, errBadLogin
	} else if err != nil {
		return "", nil, err
	}
	if !checkPassword(acc.PasswordHash, password) || !acc.IsActive {
		return "", nil, errBadLogin
	}
	token, err := s.newSession(ctx, &acc.ID, nil)
	return token, acc, err
}

var errBadStudentLogin = utils.NewError(http.StatusUnauthorized, "Incorrect student ID or password.")

func (s *PortalService) StudentLogin(ctx context.Context, code, password string) (string, *models.Student, error) {
	code = strings.TrimSpace(code)
	st, err := s.Students.GetByCode(ctx, code, s.Session())
	if errors.Is(err, utils.ErrNotFound) {
		checkPassword("", password)
		return "", nil, errBadStudentLogin
	} else if err != nil {
		return "", nil, err
	}
	if !checkPassword(st.PasswordHash, password) || !st.IsActive {
		return "", nil, errBadStudentLogin
	}
	token, err := s.newSession(ctx, nil, &st.ID)
	return token, st, err
}

func (s *PortalService) Teacher(ctx context.Context, token string) (*models.TeacherAccount, error) {
	if len(token) != 64 {
		return nil, utils.ErrUnauthorized
	}
	a, err := s.Portal.TeacherBySession(ctx, utils.HashString(token))
	if errors.Is(err, utils.ErrNotFound) {
		return nil, utils.ErrUnauthorized
	}
	return a, err
}

func (s *PortalService) StudentID(ctx context.Context, token string) (int64, error) {
	if len(token) != 64 {
		return 0, utils.ErrUnauthorized
	}
	id, err := s.Portal.StudentIDBySession(ctx, utils.HashString(token))
	if errors.Is(err, utils.ErrNotFound) {
		return 0, utils.ErrUnauthorized
	}
	return id, err
}

func (s *PortalService) Logout(ctx context.Context, token string) error {
	return s.Portal.DeleteSession(ctx, utils.HashString(token))
}

func (s *PortalService) ChangeTeacherPassword(ctx context.Context, acc *models.TeacherAccount, current, next string) error {
	if !checkPassword(acc.PasswordHash, current) {
		return utils.ValidationError(map[string]string{"current_password": "Current password is incorrect."})
	}
	return s.setTeacherPassword(ctx, acc.ID, next)
}

func (s *PortalService) setTeacherPassword(ctx context.Context, id int64, pw string) error {
	if msg := ValidatePassword(pw); msg != "" {
		return utils.ValidationError(map[string]string{"new_password": msg, "password": msg})
	}
	hash, err := HashPassword(pw)
	if err != nil {
		return err
	}
	return s.Portal.SetTeacherPassword(ctx, id, hash)
}

// ResetTeacherPassword is used by administrators.
func (s *PortalService) ResetTeacherPassword(ctx context.Context, id int64, pw string) error {
	return s.setTeacherPassword(ctx, id, pw)
}

func (s *PortalService) CreateTeacherAccount(ctx context.Context, teacherID int64, username, password string) (int64, error) {
	errs := map[string]string{}
	username = strings.TrimSpace(username)
	if !usernameRe.MatchString(username) {
		errs["username"] = "3–50 characters: letters, digits, _ . -"
	}
	if msg := ValidatePassword(password); msg != "" {
		errs["password"] = msg
	}
	if teacherID <= 0 {
		errs["teacher_id"] = "Choose a teacher."
	}
	if len(errs) > 0 {
		return 0, utils.ValidationError(errs)
	}
	hash, err := HashPassword(password)
	if err != nil {
		return 0, err
	}
	id, err := s.Portal.CreateTeacherAccount(ctx, teacherID, username, hash)
	var apiErr *utils.APIError
	if errors.As(err, &apiErr) && apiErr.Status == http.StatusConflict {
		return 0, utils.ValidationError(map[string]string{"username": "This username is taken or the teacher already has an account."})
	}
	return id, err
}

func (s *PortalService) ChangeStudentPassword(ctx context.Context, studentID int64, current, next string) error {
	st, err := s.Students.Get(ctx, studentID, s.Session())
	if err != nil {
		return err
	}
	if !checkPassword(st.PasswordHash, current) {
		return utils.ValidationError(map[string]string{"current_password": "Current password is incorrect."})
	}
	return s.SetStudentPassword(ctx, studentID, next)
}

func (s *PortalService) SetStudentPassword(ctx context.Context, studentID int64, pw string) error {
	if msg := ValidatePassword(pw); msg != "" {
		return utils.ValidationError(map[string]string{"new_password": msg, "password": msg})
	}
	hash, err := HashPassword(pw)
	if err != nil {
		return err
	}
	return s.Students.SetPassword(ctx, studentID, hash)
}

// ---------------- student validation ----------------

func ValidateStudent(in *models.StudentInput, defaultSession int) error {
	errs := map[string]string{}
	one := func(v string) string { return strings.Join(strings.Fields(utils.Clean(v)), " ") }
	in.FullName, in.FatherName, in.MotherName = one(in.FullName), one(in.FatherName), one(in.MotherName)
	in.Address, in.Gender, in.BloodGroup = one(in.Address), strings.ToLower(one(in.Gender)), strings.ToUpper(one(in.BloodGroup))
	in.Section = strings.ToUpper(one(in.Section))
	in.Comments = utils.Clean(in.Comments)
	in.PhotoURL = utils.Clean(in.PhotoURL)
	in.DateOfBirth = strings.TrimSpace(in.DateOfBirth)
	if in.IsActive == nil {
		t := true
		in.IsActive = &t
	}
	if in.SessionYear == 0 {
		in.SessionYear = defaultSession
	}

	if l := len([]rune(in.FullName)); l < 3 || l > 120 {
		errs["full_name"] = "Enter the student's full name (3–120 characters)."
	}
	if in.ClassLevel < 1 || in.ClassLevel > 12 {
		errs["class_level"] = "Class must be between 1 and 12."
	}
	if !slices.Contains(models.Sections, in.Section) {
		errs["section"] = "Section must be A, B, C or D."
	}
	if in.Roll < 1 || in.Roll > 300 {
		errs["roll"] = "Roll must be between 1 and 300."
	}
	if in.SessionYear < 2000 || in.SessionYear > 2100 {
		errs["session_year"] = "Invalid session year."
	}
	if !slices.Contains(models.BloodGroups, in.BloodGroup) {
		errs["blood_group"] = "Choose a valid blood group."
	}
	if !slices.Contains([]string{"", "male", "female", "other"}, in.Gender) {
		errs["gender"] = "Invalid gender."
	}
	if in.DateOfBirth != "" {
		if d, err := time.Parse("2006-01-02", in.DateOfBirth); err != nil || d.After(time.Now()) || d.Year() < 1950 {
			errs["date_of_birth"] = "Use a valid date (YYYY-MM-DD)."
		}
	}
	if utils.TooLong(in.FatherName, 120) {
		errs["father_name"] = "Too long."
	}
	if utils.TooLong(in.MotherName, 120) {
		errs["mother_name"] = "Too long."
	}
	if utils.TooLong(in.Address, 300) {
		errs["address"] = "At most 300 characters."
	}
	if utils.TooLong(in.Comments, 2000) {
		errs["comments"] = "At most 2000 characters."
	}
	if !utils.IsSafeURL(in.PhotoURL) {
		errs["photo_url"] = "Invalid photo URL."
	}
	if in.GuardianPhone != "" {
		p, ok := utils.NormalizePhone(in.GuardianPhone)
		if !ok {
			errs["guardian_phone"] = "Enter a valid mobile number, e.g. 01712345678."
		}
		in.GuardianPhone = p
	}
	if in.Password != "" {
		if msg := ValidatePassword(in.Password); msg != "" {
			errs["password"] = msg
		}
	}
	if len(errs) > 0 {
		return utils.ValidationError(errs)
	}
	return nil
}

// ---------------- CSV import ----------------

// ParseMarksCSV reads "student_code,subject_code,marks" rows (header optional).
// An empty marks cell removes that mark.
func ParseMarksCSV(r io.Reader, students, subjects map[string]int64) ([]models.MarkEntry, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	cr.TrimLeadingSpace = true
	var out []models.MarkEntry
	problems := map[string]string{}
	line := 0
	for {
		rec, err := cr.Read()
		if err == io.EOF {
			break
		}
		line++
		if err != nil {
			return nil, utils.NewError(http.StatusBadRequest, fmt.Sprintf("CSV error on line %d: %v", line, err))
		}
		if len(rec) == 0 || (len(rec) == 1 && strings.TrimSpace(rec[0]) == "") {
			continue
		}
		if line == 1 && strings.EqualFold(strings.TrimSpace(strings.TrimPrefix(rec[0], "\ufeff")), "student_code") {
			continue // header
		}
		key := fmt.Sprintf("line_%d", line)
		if len(rec) < 3 {
			problems[key] = "Expected 3 columns: student_code, subject_code, marks."
			continue
		}
		sid, ok := students[strings.ToUpper(strings.TrimSpace(strings.TrimPrefix(rec[0], "\ufeff")))]
		if !ok {
			problems[key] = "Unknown student code " + strconv.Quote(rec[0]) + "."
			continue
		}
		subj, ok := subjects[strings.ToUpper(strings.TrimSpace(rec[1]))]
		if !ok {
			problems[key] = "Unknown subject code " + strconv.Quote(rec[1]) + "."
			continue
		}
		entry := models.MarkEntry{StudentID: sid, SubjectID: subj}
		if v := strings.TrimSpace(rec[2]); v != "" {
			m, err := strconv.ParseFloat(v, 64)
			if err != nil {
				problems[key] = "Marks must be a number."
				continue
			}
			entry.Marks = &m
		}
		out = append(out, entry)
		if len(out) > 5000 {
			return nil, utils.NewError(http.StatusBadRequest, "At most 5000 rows per file.")
		}
	}
	if len(problems) > 0 {
		return nil, utils.ValidationError(problems)
	}
	if len(out) == 0 {
		return nil, utils.NewError(http.StatusBadRequest, "The file contains no marks.")
	}
	return out, nil
}
