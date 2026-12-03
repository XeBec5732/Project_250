// St. Joseph's High School website - Go backend
// Run with:  cd backend && go mod tidy && go run .
package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// db is the database connection used by every handler
var db *sql.DB

func main() {
	loadEnvFile("../.env")

	db = connectDB(getEnv("DATABASE_URL", "postgres://school:school@localhost:5432/school_db?sslmode=disable"))
	setupDatabase()

	mux := http.NewServeMux()

	// Public data (anyone can see)
	mux.HandleFunc("GET /api/teachers", listTeachers)
	mux.HandleFunc("GET /api/activities", listActivities)
	mux.HandleFunc("GET /api/notices", listNotices)

	// Login and logout (for both students and admins)
	mux.HandleFunc("POST /api/login", login)
	mux.HandleFunc("POST /api/logout", logout)

	// Student only
	mux.HandleFunc("GET /api/student/result", onlyFor("student", studentResult))

	// Admin only
	mux.HandleFunc("GET /api/admin/stats", onlyFor("admin", adminStats))

	mux.HandleFunc("GET /api/admin/students", onlyFor("admin", adminListStudents))
	mux.HandleFunc("POST /api/admin/students", onlyFor("admin", adminAddStudent))
	mux.HandleFunc("DELETE /api/admin/students/{id}", onlyFor("admin", deleteRow("students")))

	mux.HandleFunc("GET /api/admin/results", onlyFor("admin", adminListResults))
	mux.HandleFunc("POST /api/admin/results", onlyFor("admin", adminSaveResult))
	mux.HandleFunc("DELETE /api/admin/results/{id}", onlyFor("admin", deleteRow("results")))

	mux.HandleFunc("POST /api/admin/teachers", onlyFor("admin", adminAddTeacher))
	mux.HandleFunc("DELETE /api/admin/teachers/{id}", onlyFor("admin", deleteRow("teachers")))

	mux.HandleFunc("POST /api/admin/notices", onlyFor("admin", adminAddNotice))
	mux.HandleFunc("DELETE /api/admin/notices/{id}", onlyFor("admin", deleteRow("notices")))

	mux.HandleFunc("POST /api/admin/activities", onlyFor("admin", adminAddActivity))
	mux.HandleFunc("DELETE /api/admin/activities/{id}", onlyFor("admin", deleteRow("activities")))

	// Everything else is a website file (HTML, CSS, JS) from the project folder
	mux.HandleFunc("/", serveWebsite)

	port := getEnv("PORT", "8080")
	log.Println("Server running on http://localhost:" + port)
	server := &http.Server{
		Addr:         ":" + port,
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}
	log.Fatal(server.ListenAndServe())
}

// serveWebsite sends the HTML pages, css/ and js/ files from the project folder.
// Only these files are allowed, so nobody can download .env or the Go code.
func serveWebsite(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	if path == "/" {
		path = "/index.html"
	}

	isPage := strings.HasSuffix(path, ".html") && strings.Count(path, "/") == 1
	isAsset := strings.HasPrefix(path, "/css/") || strings.HasPrefix(path, "/js/")
	file := filepath.Join(getEnv("WEBSITE_DIR", ".."), path)
	if _, err := os.Stat(file); err != nil || (!isPage && !isAsset) || strings.Contains(path, "..") {
		page, _ := os.ReadFile(filepath.Join(getEnv("WEBSITE_DIR", ".."), "404.html"))
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusNotFound)
		w.Write(page)
		return
	}

	http.ServeFile(w, r, file)
}
