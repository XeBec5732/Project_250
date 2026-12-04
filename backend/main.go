package main

import (
	"database/sql"
	"log"
	"net/http"
	"time"
)

// St. Joseph's High School — Student Management System
// Run it with:  cd backend && go run .   then open http://localhost:8080

var db *sql.DB

func main() {
	loadEnvFile("../.env")
	loadEnvFile(".env")

	db = openDatabase(getEnv("DATABASE_PATH", "data/school.db"), getEnv("DATABASE_DIR", "../database"))
	defer db.Close()
	ensureAdmin()

	mux := http.NewServeMux()

	// public
	mux.HandleFunc("GET /api/overview", overview)
	mux.HandleFunc("POST /api/visitors", visitors)
	mux.HandleFunc("GET /api/teachers", listTeachers)
	mux.HandleFunc("GET /api/notices", listNotices)
	mux.HandleFunc("POST /api/admissions", addAdmission)
	mux.HandleFunc("POST /api/messages", addMessage)
	mux.HandleFunc("GET /api/results/{roll}", publicResult)

	// login
	mux.HandleFunc("POST /api/login", login)
	mux.HandleFunc("POST /api/logout", logout)
	mux.HandleFunc("GET /api/me", me)

	// student portal (each student sees only their own details)
	mux.HandleFunc("POST /api/student/login", studentLogin)
	mux.HandleFunc("POST /api/student/logout", studentLogout)
	mux.HandleFunc("GET /api/student/me", studentMe)
	mux.HandleFunc("POST /api/student/password", changeStudentPassword)

	// student management (admin only)
	mux.HandleFunc("GET /api/dashboard", adminOnly(dashboard))
	mux.HandleFunc("GET /api/exams", adminOnly(listExams))
	mux.HandleFunc("GET /api/students", adminOnly(listStudents))
	mux.HandleFunc("POST /api/students", adminOnly(addStudent))
	mux.HandleFunc("GET /api/students/{roll}", adminOnly(getStudent))
	mux.HandleFunc("PUT /api/students/{roll}", adminOnly(updateStudent))
	mux.HandleFunc("DELETE /api/students/{roll}", adminOnly(deleteStudent))
	mux.HandleFunc("PUT /api/students/{roll}/marks", adminOnly(saveMarks))
	mux.HandleFunc("GET /api/inbox", adminOnly(inbox))
	mux.HandleFunc("POST /api/notices", adminOnly(addNotice))
	mux.HandleFunc("DELETE /api/notices/{id}", adminOnly(deleteNotice))

	// unknown API routes get a JSON 404, everything else is the website
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) { sendError(w, 404, "Not found") })
	mux.Handle("/", http.FileServer(http.Dir(getEnv("FRONTEND_DIR", "../frontend"))))

	addr := ":" + getEnv("PORT", "8080")
	log.Println("St. Joseph's High School website running at http://localhost" + addr)
	server := &http.Server{Addr: addr, Handler: logRequests(mux), ReadHeaderTimeout: 10 * time.Second}
	log.Fatal(server.ListenAndServe())
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s (%v)", r.Method, r.URL.Path, time.Since(start).Round(time.Millisecond))
	})
}
