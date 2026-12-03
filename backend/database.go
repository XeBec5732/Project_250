package main

import (
	"database/sql"
	"log"
	"os"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib" // PostgreSQL driver
)

// connectDB opens the connection. When we use Docker the database may need a few
// seconds to start, so we try again a few times.
func connectDB(url string) *sql.DB {
	conn, err := sql.Open("pgx", url)
	if err != nil {
		log.Fatal(err)
	}
	for i := 1; i <= 15; i++ {
		if err = conn.Ping(); err == nil {
			log.Println("Connected to PostgreSQL")
			return conn
		}
		log.Println("Waiting for database...", err)
		time.Sleep(2 * time.Second)
	}
	log.Fatal("Could not connect to database: ", err)
	return nil
}

// setupDatabase creates the tables the first time the server runs.
func setupDatabase() {
	var exists bool
	db.QueryRow("SELECT to_regclass('public.students') IS NOT NULL").Scan(&exists)

	if !exists {
		log.Println("First run: creating tables...")
		runSQLFile(getEnv("DATABASE_DIR", "../database") + "/schema.sql")

		if getEnv("LOAD_TEST_DATA", "true") == "true" {
			log.Println("Loading test data...")
			runSQLFile(getEnv("DATABASE_DIR", "../database") + "/seed.sql")
		}
	}

	createFirstAdmin()
	setDemoPasswords()
}

func runSQLFile(path string) {
	content, err := os.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}
	if _, err := db.Exec(string(content)); err != nil {
		log.Fatal("Error in ", path, ": ", err)
	}
}

// createFirstAdmin makes the admin account from the .env file if there is no admin yet.
func createFirstAdmin() {
	var count int
	db.QueryRow("SELECT COUNT(*) FROM admins").Scan(&count)
	if count > 0 {
		return
	}
	username := getEnv("ADMIN_USERNAME", "admin")
	password := getEnv("ADMIN_PASSWORD", "admin123")
	db.Exec("INSERT INTO admins (username, password_hash) VALUES ($1, $2)", username, hashPassword(password))
	log.Println("Admin account created:", username)
}

// setDemoPasswords gives test teachers and students a password if they don't have one.
func setDemoPasswords() {
	db.Exec("UPDATE teachers SET password_hash = $1 WHERE username IS NOT NULL AND password_hash = ''",
		hashPassword(getEnv("TEACHER_PASSWORD", "teacher123")))
	db.Exec("UPDATE students SET password_hash = $1 WHERE password_hash = ''",
		hashPassword(getEnv("STUDENT_PASSWORD", "student123")))
}
