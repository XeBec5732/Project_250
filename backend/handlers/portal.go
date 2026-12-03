package handlers

import (
	"encoding/csv"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/stjoseph-khulna/school-website/backend/middleware"
	"github.com/stjoseph-khulna/school-website/backend/models"
	"github.com/stjoseph-khulna/school-website/backend/services"
	"github.com/stjoseph-khulna/school-website/backend/utils"
)

func (h *Handler) setPortalCookie(w http.ResponseWriter, name, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{Name: name, Value: value, Path: "/", MaxAge: maxAge,
		HttpOnly: true, Secure: h.Cfg.CookieSecure, SameSite: http.SameSiteStrictMode})
}

func (h *Handler) portalLogout(cookie string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if c, err := r.Cookie(cookie); err == nil {
			_ = h.Portal.Logout(r.Context(), c.Value)
		}
		h.setPortalCookie(w, cookie, "", -1)
		utils.WriteJSON(w, http.StatusOK, map[string]string{"message": "Logged out."})
	}
}

func (h *Handler) TeacherLogout() http.HandlerFunc {
	return h.portalLogout(middleware.TeacherCookie)
}
func (h *Handler) StudentLogout() http.HandlerFunc {
	return h.portalLogout(middleware.StudentCookie)
}

type passwordChange struct {
	Current string `json:"current_password"`
	New     string `json:"new_password"`
}

func queryInt(r *http.Request, key string) int {
	n, _ := strconv.Atoi(r.URL.Query().Get(key))
	return n
}

// =====================================================================
// Student portal — a student only ever sees their own record
// =====================================================================

func (h *Handler) StudentLogin(w http.ResponseWriter, r *http.Request) {
	var in struct {
		StudentCode string `json:"student_code"`
		Password    string `json:"password"`
	}
	if err := utils.DecodeJSON(r, &in); err != nil {
		utils.WriteError(w, err)
		return
	}
	token, st, err := h.Portal.StudentLogin(r.Context(), in.StudentCode, in.Password)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	h.setPortalCookie(w, middleware.StudentCookie, token, int(h.Cfg.SessionTTL.Seconds()))
	utils.WriteJSON(w, http.StatusOK, st)
}

func (h *Handler) StudentMe(w http.ResponseWriter, r *http.Request) {
	st, err := h.Students.Get(r.Context(), middleware.CurrentStudentID(r), h.Session)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	ach, err := h.Students.Achievements(r.Context(), st.ID)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusOK, map[string]any{"student": st, "achievements": ach, "session": h.Session})
}

func (h *Handler) StudentResults(w http.ResponseWriter, r *http.Request) {
	res, err := h.Students.Results(r.Context(), middleware.CurrentStudentID(r), true)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusOK, map[string]any{"items": res})
}

func (h *Handler) StudentChangePassword(w http.ResponseWriter, r *http.Request) {
	var in passwordChange
	if err := utils.DecodeJSON(r, &in); err != nil {
		utils.WriteError(w, err)
		return
	}
	if err := h.Portal.ChangeStudentPassword(r.Context(), middleware.CurrentStudentID(r), in.Current, in.New); err != nil {
		utils.WriteError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusOK, map[string]string{"message": "Password changed. Please log in again."})
}

// =====================================================================
// Teacher portal — manage students, marks and exams
// =====================================================================

func (h *Handler) TeacherLogin(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := utils.DecodeJSON(r, &in); err != nil {
		utils.WriteError(w, err)
		return
	}
	token, acc, err := h.Portal.TeacherLogin(r.Context(), in.Username, in.Password)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	h.setPortalCookie(w, middleware.TeacherCookie, token, int(h.Cfg.SessionTTL.Seconds()))
	utils.WriteJSON(w, http.StatusOK, acc)
}

func (h *Handler) TeacherMe(w http.ResponseWriter, r *http.Request) {
	utils.WriteJSON(w, http.StatusOK, middleware.CurrentTeacher(r))
}

func (h *Handler) TeacherChangePassword(w http.ResponseWriter, r *http.Request) {
	var in passwordChange
	if err := utils.DecodeJSON(r, &in); err != nil {
		utils.WriteError(w, err)
		return
	}
	if err := h.Portal.ChangeTeacherPassword(r.Context(), middleware.CurrentTeacher(r), in.Current, in.New); err != nil {
		utils.WriteError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusOK, map[string]string{"message": "Password changed. Please log in again."})
}

// TeacherMeta returns lookup lists the portal needs to build its forms.
func (h *Handler) TeacherMeta(w http.ResponseWriter, r *http.Request) {
	exams, err := h.Results.Exams(r.Context())
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	subjects := map[int][]models.Subject{}
	for c := 1; c <= 12; c++ {
		s, err := h.Results.Subjects(r.Context(), c)
		if err != nil {
			utils.WriteError(w, err)
			return
		}
		if len(s) > 0 {
			subjects[c] = s
		}
	}
	utils.WriteJSON(w, http.StatusOK, map[string]any{
		"session": h.Session, "exams": exams, "subjects_by_class": subjects,
		"sections": models.Sections, "blood_groups": models.BloodGroups, "exam_terms": models.ExamTerms,
	})
}

func (h *Handler) TeacherOverview(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	exams, err := h.Results.Exams(ctx)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	examID := int64(queryInt(r, "exam_id"))
	if examID == 0 {
		for _, e := range exams { // latest exam that has results
			if e.ResultCount > 0 {
				examID = e.ID
				break
			}
		}
	}
	stats, err := h.Results.ClassStats(ctx, examID)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	counts, err := h.Results.EnrollmentCounts(ctx, h.Session)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusOK, map[string]any{"session": h.Session, "exam_id": examID, "class_stats": stats, "enrollment": counts})
}

// ---------- students ----------

func (h *Handler) TeacherListStudents(w http.ResponseWriter, r *http.Request) {
	limit, offset, page := utils.Pagination(r, 50, 200)
	f := models.StudentFilter{
		Session: h.Session, ClassLevel: queryInt(r, "class"), Section: strings.ToUpper(r.URL.Query().Get("section")),
		Search: strings.TrimSpace(r.URL.Query().Get("q")), Limit: limit, Offset: offset,
	}
	if s := queryInt(r, "session"); s >= 2000 && s <= 2100 {
		f.Session = s
	}
	if len(f.Search) > 100 {
		f.Search = f.Search[:100]
	}
	list, total, err := h.Students.List(r.Context(), f)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusOK, listResponse{Items: list, Total: total, Page: page, Limit: limit})
}

func (h *Handler) TeacherGetStudent(w http.ResponseWriter, r *http.Request) {
	id, err := utils.PathID(r)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	st, err := h.Students.Get(r.Context(), id, h.Session)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	results, err := h.Students.Results(r.Context(), id, false)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	ach, err := h.Students.Achievements(r.Context(), id)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusOK, map[string]any{"student": st, "results": results, "achievements": ach})
}

func (h *Handler) TeacherCreateStudent(w http.ResponseWriter, r *http.Request) {
	var in models.StudentInput
	if err := utils.DecodeJSON(r, &in); err != nil {
		utils.WriteError(w, err)
		return
	}
	if err := services.ValidateStudent(&in, h.Session); err != nil {
		utils.WriteError(w, err)
		return
	}
	hash := ""
	if in.Password != "" {
		var err error
		if hash, err = services.HashPassword(in.Password); err != nil {
			utils.WriteError(w, err)
			return
		}
	}
	id, err := h.Students.Create(r.Context(), in, hash)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	st, err := h.Students.Get(r.Context(), id, in.SessionYear)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusCreated, st)
}

func (h *Handler) TeacherUpdateStudent(w http.ResponseWriter, r *http.Request) {
	id, err := utils.PathID(r)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	var in models.StudentInput
	if err := utils.DecodeJSON(r, &in); err != nil {
		utils.WriteError(w, err)
		return
	}
	in.Password = ""
	if err := services.ValidateStudent(&in, h.Session); err != nil {
		utils.WriteError(w, err)
		return
	}
	if err := h.Students.Update(r.Context(), id, in); err != nil {
		utils.WriteError(w, err)
		return
	}
	st, err := h.Students.Get(r.Context(), id, in.SessionYear)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusOK, st)
}

func (h *Handler) TeacherDeleteStudent(w http.ResponseWriter, r *http.Request) {
	id, err := utils.PathID(r)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	if err := h.Students.Delete(r.Context(), id); err != nil {
		utils.WriteError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) TeacherSetStudentPassword(w http.ResponseWriter, r *http.Request) {
	id, err := utils.PathID(r)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	var in struct {
		Password string `json:"password"`
	}
	if err := utils.DecodeJSON(r, &in); err != nil {
		utils.WriteError(w, err)
		return
	}
	if err := h.Portal.SetStudentPassword(r.Context(), id, in.Password); err != nil {
		utils.WriteError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusOK, map[string]string{"message": "Student password updated."})
}

// ---------- achievements for a student ----------

func (h *Handler) TeacherAddAchievement(w http.ResponseWriter, r *http.Request) {
	in, err := decodeMap(r)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	res := models.Resources["achievements"]
	values, err := services.ValidateResource(res, in)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	sid, _ := values["student_id"].(int64)
	st, err := h.Students.Get(r.Context(), sid, h.Session)
	if err != nil {
		utils.WriteError(w, utils.ValidationError(map[string]string{"student_id": "Student not found."}))
		return
	}
	values["student_name"] = st.FullName
	if st.ClassLevel != nil && values["class_name"] == "" {
		values["class_name"] = fmt.Sprintf("Class %d", *st.ClassLevel)
	}
	id, err := h.Resources.Create(r.Context(), res, values)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	item, err := h.Resources.Get(r.Context(), res, id, false)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusCreated, item)
}

func (h *Handler) TeacherDeleteAchievement(w http.ResponseWriter, r *http.Request) {
	h.AdminDelete("achievements")(w, r)
}

// ---------- exams ----------

func (h *Handler) TeacherCreateExam(w http.ResponseWriter, r *http.Request) {
	var in models.Exam
	if err := utils.DecodeJSON(r, &in); err != nil {
		utils.WriteError(w, err)
		return
	}
	in.Name = strings.Join(strings.Fields(utils.Clean(in.Name)), " ")
	errs := map[string]string{}
	if in.SessionYear == 0 {
		in.SessionYear = int64(h.Session)
	}
	if in.SessionYear < 2000 || in.SessionYear > 2100 {
		errs["session_year"] = "Invalid session."
	}
	if !slices.Contains(models.ExamTerms, in.Term) {
		errs["term"] = "Choose a term."
	}
	if in.Name == "" || utils.TooLong(in.Name, 120) {
		errs["name"] = "Enter an exam name (max 120 characters)."
	}
	if in.ExamDate != nil && *in.ExamDate != "" {
		if _, err := time.Parse("2006-01-02", *in.ExamDate); err != nil {
			errs["exam_date"] = "Use YYYY-MM-DD."
		}
	}
	if len(errs) > 0 {
		utils.WriteError(w, utils.ValidationError(errs))
		return
	}
	id, err := h.Results.CreateExam(r.Context(), in)
	if err != nil {
		if apiErr, ok := err.(*utils.APIError); ok && apiErr.Status == http.StatusConflict {
			err = utils.ValidationError(map[string]string{"term": "This session already has an exam for that term."})
		}
		utils.WriteError(w, err)
		return
	}
	e, err := h.Results.Exam(r.Context(), id)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusCreated, e)
}

func (h *Handler) TeacherPublishExam(w http.ResponseWriter, r *http.Request) {
	id, err := utils.PathID(r)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	var in struct {
		IsPublished bool `json:"is_published"`
	}
	if err := utils.DecodeJSON(r, &in); err != nil {
		utils.WriteError(w, err)
		return
	}
	if err := h.Results.SetExamPublished(r.Context(), id, in.IsPublished); err != nil {
		utils.WriteError(w, err)
		return
	}
	e, err := h.Results.Exam(r.Context(), id)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusOK, e)
}

// ---------- marks ----------

func (h *Handler) markSheetParams(r *http.Request) (int64, int, string, error) {
	examID := int64(queryInt(r, "exam_id"))
	class := queryInt(r, "class")
	section := strings.ToUpper(r.URL.Query().Get("section"))
	if examID <= 0 || class < 1 || class > 12 || !slices.Contains(models.Sections, section) {
		return 0, 0, "", utils.NewError(http.StatusBadRequest, "exam_id, class and section are required.")
	}
	return examID, class, section, nil
}

func (h *Handler) TeacherMarkSheet(w http.ResponseWriter, r *http.Request) {
	examID, class, section, err := h.markSheetParams(r)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	sheet, err := h.Results.MarkSheet(r.Context(), examID, class, section)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusOK, sheet)
}

func (h *Handler) TeacherSaveMarks(w http.ResponseWriter, r *http.Request) {
	var in models.MarksInput
	if err := utils.DecodeJSON(r, &in); err != nil {
		utils.WriteError(w, err)
		return
	}
	if in.ExamID <= 0 || len(in.Entries) == 0 || len(in.Entries) > 5000 {
		utils.WriteError(w, utils.NewError(http.StatusBadRequest, "Provide exam_id and 1–5000 entries."))
		return
	}
	saved, removed, err := h.Results.SaveMarks(r.Context(), in.ExamID, in.Entries, middleware.CurrentTeacher(r).ID)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusOK, map[string]int{"saved": saved, "removed": removed})
}

// TeacherImportMarks accepts a CSV upload (student_code,subject_code,marks).
func (h *Handler) TeacherImportMarks(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 2<<20)
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		utils.WriteError(w, utils.NewError(http.StatusBadRequest, "Upload a CSV file (max 2 MB) in the 'file' field."))
		return
	}
	defer r.MultipartForm.RemoveAll()
	examID, _ := strconv.ParseInt(r.FormValue("exam_id"), 10, 64)
	if examID <= 0 {
		utils.WriteError(w, utils.NewError(http.StatusBadRequest, "Choose an exam."))
		return
	}
	file, _, err := r.FormFile("file")
	if err != nil {
		utils.WriteError(w, utils.NewError(http.StatusBadRequest, "No file uploaded."))
		return
	}
	defer file.Close()
	students, err := h.Results.StudentIDsByCode(r.Context())
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	subjects, err := h.Results.SubjectIDsByCode(r.Context())
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	entries, err := services.ParseMarksCSV(file, students, subjects)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	saved, removed, err := h.Results.SaveMarks(r.Context(), examID, entries, middleware.CurrentTeacher(r).ID)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusOK, map[string]int{"rows": len(entries), "saved": saved, "removed": removed})
}

// TeacherMarksTemplate downloads a CSV of a class/section with current marks,
// ready to fill in a spreadsheet and import again.
func (h *Handler) TeacherMarksTemplate(w http.ResponseWriter, r *http.Request) {
	examID, class, section, err := h.markSheetParams(r)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	sheet, err := h.Results.MarkSheet(r.Context(), examID, class, section)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="marks_exam%d_class%d%s.csv"`, examID, class, section))
	cw := csv.NewWriter(w)
	cw.Write([]string{"student_code", "subject_code", "marks", "student_name", "subject", "full_marks"})
	for _, st := range sheet.Students {
		for _, sub := range sheet.Subjects {
			m := ""
			if v, ok := st.Marks[strconv.FormatInt(sub.ID, 10)]; ok {
				m = strconv.FormatFloat(v, 'f', -1, 64)
			}
			cw.Write([]string{st.StudentCode, sub.Code, m, st.FullName, sub.Name, strconv.FormatInt(sub.FullMarks, 10)})
		}
	}
	cw.Flush()
}

// =====================================================================
// Admin: teacher login accounts
// =====================================================================

func (h *Handler) ListTeacherAccounts(w http.ResponseWriter, r *http.Request) {
	list, err := h.Portal.Portal.ListTeacherAccounts(r.Context())
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusOK, listResponse{Items: list, Total: int64(len(list)), Page: 1, Limit: len(list)})
}

func (h *Handler) CreateTeacherAccount(w http.ResponseWriter, r *http.Request) {
	var in struct {
		TeacherID int64  `json:"teacher_id"`
		Username  string `json:"username"`
		Password  string `json:"password"`
	}
	if err := utils.DecodeJSON(r, &in); err != nil {
		utils.WriteError(w, err)
		return
	}
	id, err := h.Portal.CreateTeacherAccount(r.Context(), in.TeacherID, in.Username, in.Password)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	acc, err := h.Portal.Portal.TeacherAccount(r.Context(), id)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusCreated, acc)
}

// UpdateTeacherAccount toggles is_active and/or resets the password.
func (h *Handler) UpdateTeacherAccount(w http.ResponseWriter, r *http.Request) {
	id, err := utils.PathID(r)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	var in struct {
		IsActive *bool  `json:"is_active"`
		Password string `json:"password"`
	}
	if err := utils.DecodeJSON(r, &in); err != nil {
		utils.WriteError(w, err)
		return
	}
	if in.IsActive != nil {
		if err := h.Portal.Portal.SetTeacherActive(r.Context(), id, *in.IsActive); err != nil {
			utils.WriteError(w, err)
			return
		}
	}
	if in.Password != "" {
		if err := h.Portal.ResetTeacherPassword(r.Context(), id, in.Password); err != nil {
			utils.WriteError(w, err)
			return
		}
	}
	acc, err := h.Portal.Portal.TeacherAccount(r.Context(), id)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusOK, acc)
}

func (h *Handler) DeleteTeacherAccount(w http.ResponseWriter, r *http.Request) {
	id, err := utils.PathID(r)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	if err := h.Portal.Portal.DeleteTeacherAccount(r.Context(), id); err != nil {
		utils.WriteError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// =====================================================================
// Public aggregate statistics (no personal data)
// =====================================================================

func (h *Handler) PublicStats(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	counts, err := h.Results.EnrollmentCounts(ctx, h.Session)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	var total int64
	for _, c := range counts {
		total += c.Students
	}
	var teachers, alumni int64
	if err := h.DB.QueryRowContext(ctx, `SELECT (SELECT COUNT(*) FROM teachers WHERE is_active), (SELECT COUNT(*) FROM alumni)`).Scan(&teachers, &alumni); err != nil {
		utils.WriteError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusOK, map[string]any{
		"session": h.Session, "students": total, "teachers": teachers, "alumni": alumni, "classes": counts,
	})
}
