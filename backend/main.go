package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
)

var db *sql.DB

func main() {
	loadEnvFile("../.env")

	db = connectDB(getEnv("DATABASE_URL", "postgres://school:school@localhost:5432/school_db?sslmode=disable"))
	setupDatabase()

	mux := http.NewServeMux()

	// public pages use these
	mux.HandleFunc("GET /api/school", getSchool)
	mux.HandleFunc("GET /api/teachers", getTeachers)
	mux.HandleFunc("GET /api/staff", getStaff)
	mux.HandleFunc("GET /api/notices", getNotices)
	mux.HandleFunc("GET /api/events", getEvents)
	mux.HandleFunc("GET /api/alumni", getAlumni)
	mux.HandleFunc("GET /api/achievements", getAchievements)
	mux.HandleFunc("GET /api/gallery", getGallery)
	mux.HandleFunc("GET /api/stats", getStats)
	mux.HandleFunc("POST /api/admissions", addAdmission)
	mux.HandleFunc("POST /api/visit", countVisit)

	// login / logout (same for admin, teacher and student)
	mux.HandleFunc("POST /api/login", login)
	mux.HandleFunc("POST /api/logout", logout)
	mux.HandleFunc("GET /api/me", me)
	mux.HandleFunc("PUT /api/password", changePassword)

	// admin panel
	mux.HandleFunc("GET /api/admin/dashboard", only("admin", adminDashboard))
	mux.HandleFunc("PUT /api/admin/school", only("admin", updateSchool))
	mux.HandleFunc("GET /api/admin/admissions", only("admin", listAdmissions))
	mux.HandleFunc("PUT /api/admin/admissions/{id}", only("admin", updateAdmission))
	mux.HandleFunc("DELETE /api/admin/admissions/{id}", only("admin", deleteAdmission))
	mux.HandleFunc("PUT /api/admin/teachers/{id}/password", only("admin", setTeacherPassword))
	mux.HandleFunc("GET /api/admin/{table}", only("admin", listRows))
	mux.HandleFunc("POST /api/admin/{table}", only("admin", addRow))
	mux.HandleFunc("PUT /api/admin/{table}/{id}", only("admin", updateRow))
	mux.HandleFunc("DELETE /api/admin/{table}/{id}", only("admin", deleteRow))

	// teacher panel
	mux.HandleFunc("GET /api/teacher/students", only("teacher", listStudents))
	mux.HandleFunc("GET /api/teacher/students/{id}", only("teacher", getStudent))
	mux.HandleFunc("POST /api/teacher/students", only("teacher", addStudent))
	mux.HandleFunc("PUT /api/teacher/students/{id}", only("teacher", updateStudent))
	mux.HandleFunc("DELETE /api/teacher/students/{id}", only("teacher", deleteStudent))
	mux.HandleFunc("PUT /api/teacher/students/{id}/password", only("teacher", setStudentPassword))
	mux.HandleFunc("POST /api/teacher/achievements", only("teacher", addAchievement))
	mux.HandleFunc("DELETE /api/teacher/achievements/{id}", only("teacher", deleteAchievement))
	mux.HandleFunc("GET /api/teacher/exams", only("teacher", listExams))
	mux.HandleFunc("POST /api/teacher/exams", only("teacher", addExam))
	mux.HandleFunc("PUT /api/teacher/exams/{id}", only("teacher", publishExam))
	mux.HandleFunc("GET /api/teacher/marks", only("teacher", getMarkSheet))
	mux.HandleFunc("POST /api/teacher/marks", only("teacher", saveMarks))
	mux.HandleFunc("POST /api/teacher/marks/upload", only("teacher", uploadMarksCSV))
	mux.HandleFunc("GET /api/teacher/summary", only("teacher", classSummary))

	// student panel
	mux.HandleFunc("GET /api/student/profile", only("student", studentProfile))
	mux.HandleFunc("GET /api/student/results", only("student", studentResults))

	// file upload (admin or teacher)
	mux.HandleFunc("POST /api/upload", uploadFile)

	// html, css, js and uploaded files
	os.MkdirAll("uploads", 0755)
	mux.Handle("GET /uploads/", http.StripPrefix("/uploads/", http.FileServer(http.Dir("uploads"))))
	mux.Handle("GET /", http.FileServer(http.Dir(getEnv("FRONTEND_DIR", "../frontend"))))

	port := getEnv("PORT", "8080")
	log.Println("Server running on http://localhost:" + port)
	log.Fatal(http.ListenAndServe(":"+port, logRequests(mux)))
}

// logRequests prints every request in the terminal (helps while testing)
func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Println(r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}
