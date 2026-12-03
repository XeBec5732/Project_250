package main

import (
	"database/sql"
	"log"
	"os"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib" // PostgreSQL driver
)

// connectDB opens the database connection. With Docker the database can take a
// few seconds to start, so we try again a few times.
func connectDB(url string) *sql.DB {
	conn, err := sql.Open("pgx", url)
	if err != nil {
		log.Fatal(err)
	}
	for i := 0; i < 15; i++ {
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

// setupDatabase creates the tables and test data the first time the server runs.
func setupDatabase() {
	var exists bool
	db.QueryRow("SELECT to_regclass('public.students') IS NOT NULL").Scan(&exists)

	if !exists {
		dir := getEnv("DATABASE_DIR", "../database")
		log.Println("First run: creating tables")
		runSQLFile(dir + "/schema.sql")

		if getEnv("LOAD_TEST_DATA", "true") == "true" {
			log.Println("Loading test data")
			runSQLFile(dir + "/seed.sql")
		}
	}

	createFirstAdmin()

	// remove old login sessions that already expired
	db.Exec("DELETE FROM sessions WHERE expires_at < NOW()")

	// Students added by seed.sql have no password yet, so give them the demo password
	db.Exec("UPDATE students SET password_hash = $1 WHERE password_hash = ''",
		hashPassword(getEnv("STUDENT_PASSWORD", "student123")))
}

// runSQLFile runs all SQL commands inside a .sql file
func runSQLFile(path string) {
	content, err := os.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}
	if _, err := db.Exec(string(content)); err != nil {
		log.Fatal("Error in ", path, ": ", err)
	}
}

// createFirstAdmin makes the admin account from the .env file if there is no admin yet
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
