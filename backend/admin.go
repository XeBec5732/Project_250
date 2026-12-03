package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

// Tables the admin can add / edit / delete, with the columns the form can change.
// Column names come only from this list, and values are always sent as $1, $2 ...
// so nobody can inject SQL through the form.
var adminTables = map[string][]string{
	"teachers": {"name", "designation", "subject", "qualification", "photo", "username"},
	"staff":    {"name", "designation", "category", "description"},
	"notices":  {"title", "category", "description", "pdf", "important"},
	"events":   {"title", "type", "category", "description", "event_date", "image"},
	"alumni":   {"name", "batch", "profession", "quote"},
	"gallery":  {"title", "image"},
}

// GET /api/admin/{table}
func listRows(w http.ResponseWriter, r *http.Request, adminID int) {
	table := r.PathValue("table")
	columns, ok := adminTables[table]
	if !ok {
		sendError(w, 404, "Unknown table")
		return
	}
	queryList(w, "SELECT id, "+strings.Join(columns, ", ")+" FROM "+table+" ORDER BY id DESC")
}

// formValues reads the JSON form and returns the values in the same order as columns.
// Empty values become NULL.
func formValues(r *http.Request, columns []string) ([]any, error) {
	var form map[string]any
	if err := readJSON(r, &form); err != nil {
		return nil, err
	}
	values := []any{}
	for _, col := range columns {
		v := form[col]
		if v == nil || v == "" {
			values = append(values, nil)
		} else {
			values = append(values, fmt.Sprint(v))
		}
	}
	if values[0] == nil {
		return nil, fmt.Errorf("%s is required", columns[0])
	}
	return values, nil
}

// POST /api/admin/{table}
func addRow(w http.ResponseWriter, r *http.Request, adminID int) {
	table := r.PathValue("table")
	columns, ok := adminTables[table]
	if !ok {
		sendError(w, 404, "Unknown table")
		return
	}
	values, err := formValues(r, columns)
	if err != nil {
		sendError(w, 400, err.Error())
		return
	}
	placeholders := []string{}
	for i := range columns {
		placeholders = append(placeholders, fmt.Sprintf("$%d", i+1))
	}
	query := "INSERT INTO " + table + " (" + strings.Join(columns, ", ") + ") VALUES (" + strings.Join(placeholders, ", ") + ")"
	if _, err := db.Exec(query, values...); err != nil {
		sendError(w, 400, "Could not save: "+err.Error())
		return
	}
	sendJSON(w, 201, map[string]string{"message": "Saved"})
}

// PUT /api/admin/{table}/{id}
func updateRow(w http.ResponseWriter, r *http.Request, adminID int) {
	table := r.PathValue("table")
	columns, ok := adminTables[table]
	if !ok {
		sendError(w, 404, "Unknown table")
		return
	}
	values, err := formValues(r, columns)
	if err != nil {
		sendError(w, 400, err.Error())
		return
	}
	sets := []string{}
	for i, col := range columns {
		sets = append(sets, fmt.Sprintf("%s = $%d", col, i+1))
	}
	values = append(values, getID(r))
	query := fmt.Sprintf("UPDATE %s SET %s WHERE id = $%d", table, strings.Join(sets, ", "), len(values))
	if _, err := db.Exec(query, values...); err != nil {
		sendError(w, 400, "Could not update: "+err.Error())
		return
	}
	sendJSON(w, 200, map[string]string{"message": "Updated"})
}

// DELETE /api/admin/{table}/{id}
func deleteRow(w http.ResponseWriter, r *http.Request, adminID int) {
	table := r.PathValue("table")
	if _, ok := adminTables[table]; !ok {
		sendError(w, 404, "Unknown table")
		return
	}
	db.Exec("DELETE FROM "+table+" WHERE id = $1", getID(r))
	sendJSON(w, 200, map[string]string{"message": "Deleted"})
}

// PUT /api/admin/teachers/{id}/password - admin sets a teacher's login password
func setTeacherPassword(w http.ResponseWriter, r *http.Request, adminID int) {
	var body struct {
		Password string `json:"password"`
	}
	readJSON(r, &body)
	if len(body.Password) < 6 {
		sendError(w, 400, "Password must be at least 6 characters")
		return
	}
	db.Exec("UPDATE teachers SET password_hash = $1 WHERE id = $2", hashPassword(body.Password), getID(r))
	sendJSON(w, 200, map[string]string{"message": "Password set"})
}

// GET /api/admin/dashboard - numbers for the dashboard cards
func adminDashboard(w http.ResponseWriter, r *http.Request, adminID int) {
	counts := map[string]int{}
	queries := map[string]string{
		"visitors":   "SELECT COUNT(*) FROM visits",
		"teachers":   "SELECT COUNT(*) FROM teachers",
		"students":   "SELECT COUNT(*) FROM students",
		"notices":    "SELECT COUNT(*) FROM notices",
		"events":     "SELECT COUNT(*) FROM events",
		"alumni":     "SELECT COUNT(*) FROM alumni",
		"pending":    "SELECT COUNT(*) FROM admissions WHERE status = 'pending'",
		"admissions": "SELECT COUNT(*) FROM admissions",
	}
	for name, q := range queries {
		var n int
		db.QueryRow(q).Scan(&n)
		counts[name] = n
	}
	sendJSON(w, 200, counts)
}

// PUT /api/admin/school
func updateSchool(w http.ResponseWriter, r *http.Request, adminID int) {
	var s map[string]string
	readJSON(r, &s)
	if s["name"] == "" {
		sendError(w, 400, "School name is required")
		return
	}
	_, err := db.Exec(`UPDATE school_info SET name=$1, address=$2, phone=$3, email=$4, about=$5, history=$6,
		mission=$7, vision=$8, principal_name=$9, principal_message=$10, admission_info=$11,
		motto=$12, facebook=$13, philosophy=$14, campus_info=$15 WHERE id = 1`,
		s["name"], s["address"], s["phone"], s["email"], s["about"], s["history"],
		s["mission"], s["vision"], s["principal_name"], s["principal_message"], s["admission_info"],
		s["motto"], s["facebook"], s["philosophy"], s["campus_info"])
	if err != nil {
		sendError(w, 500, err.Error())
		return
	}
	sendJSON(w, 200, map[string]string{"message": "School information updated"})
}

func listAdmissions(w http.ResponseWriter, r *http.Request, adminID int) {
	queryList(w, "SELECT * FROM admissions ORDER BY created_at DESC")
}

// PUT /api/admin/admissions/{id}  body: {"status": "accepted"}
func updateAdmission(w http.ResponseWriter, r *http.Request, adminID int) {
	var body struct {
		Status string `json:"status"`
	}
	readJSON(r, &body)
	if body.Status != "pending" && body.Status != "accepted" && body.Status != "rejected" {
		sendError(w, 400, "Status must be pending, accepted or rejected")
		return
	}
	db.Exec("UPDATE admissions SET status = $1 WHERE id = $2", body.Status, getID(r))
	sendJSON(w, 200, map[string]string{"message": "Status updated"})
}

func deleteAdmission(w http.ResponseWriter, r *http.Request, adminID int) {
	db.Exec("DELETE FROM admissions WHERE id = $1", getID(r))
	sendJSON(w, 200, map[string]string{"message": "Deleted"})
}

// POST /api/upload - saves an image or PDF in the uploads folder (admin or teacher only)
func uploadFile(w http.ResponseWriter, r *http.Request) {
	role, _ := currentUser(r)
	if role != "admin" && role != "teacher" {
		sendError(w, 401, "Please log in")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 5<<20) // 5 MB limit
	file, _, err := r.FormFile("file")
	if err != nil {
		sendError(w, 400, "No file or file is bigger than 5 MB")
		return
	}
	defer file.Close()

	// check the real file type from the first bytes, not from the file name
	start := make([]byte, 512)
	n, _ := file.Read(start)
	extensions := map[string]string{"image/jpeg": ".jpg", "image/png": ".png", "application/pdf": ".pdf"}
	ext, ok := extensions[http.DetectContentType(start[:n])]
	if !ok {
		sendError(w, 400, "Only JPG, PNG and PDF files are allowed")
		return
	}

	random := make([]byte, 8)
	rand.Read(random)
	name := hex.EncodeToString(random) + ext
	out, err := os.Create("uploads/" + name)
	if err != nil {
		sendError(w, 500, "Could not save file")
		return
	}
	defer out.Close()
	out.Write(start[:n])
	io.Copy(out, file)

	sendJSON(w, 201, map[string]string{"url": "/uploads/" + name})
}
