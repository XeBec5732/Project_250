package main

import (
	"bufio"
	"encoding/json"
	"net/http"
	"os"
	"strings"
)

// sendJSON sends any Go value to the browser as JSON
func sendJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// sendError sends {"error": "message"}
func sendError(w http.ResponseWriter, status int, message string) {
	sendJSON(w, status, map[string]string{"error": message})
}

// readJSON reads the JSON body that the browser sent (max 1 MB)
func readJSON(r *http.Request, v any) error {
	r.Body = http.MaxBytesReader(nil, r.Body, 1<<20)
	return json.NewDecoder(r.Body).Decode(v)
}

// getEnv reads a setting, or uses the default value if it is not set
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// loadEnvFile reads KEY=VALUE lines from the .env file (if the file exists)
func loadEnvFile(path string) {
	file, err := os.Open(path)
	if err != nil {
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, found := strings.Cut(line, "=")
		if found && os.Getenv(key) == "" {
			os.Setenv(strings.TrimSpace(key), strings.TrimSpace(value))
		}
	}
}

// grade converts marks (out of 100) to a letter grade and grade point (Bangladesh system)
func grade(marks int) (string, float64) {
	switch {
	case marks >= 80:
		return "A+", 5.0
	case marks >= 70:
		return "A", 4.0
	case marks >= 60:
		return "A-", 3.5
	case marks >= 50:
		return "B", 3.0
	case marks >= 40:
		return "C", 2.0
	case marks >= 33:
		return "D", 1.0
	}
	return "F", 0.0
}

// gradeFromGPA gives the overall letter grade for a GPA
func gradeFromGPA(gpa float64) string {
	switch {
	case gpa >= 5:
		return "A+"
	case gpa >= 4:
		return "A"
	case gpa >= 3.5:
		return "A-"
	case gpa >= 3:
		return "B"
	case gpa >= 2:
		return "C"
	case gpa >= 1:
		return "D"
	}
	return "F"
}
