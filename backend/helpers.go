package main

import (
	"bufio"
	"encoding/json"
	"net/http"
	"os"
	"strconv"
	"strings"
)

func sendJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func sendError(w http.ResponseWriter, status int, message string) {
	sendJSON(w, status, map[string]string{"error": message})
}

func readJSON(r *http.Request, v any) error {
	return json.NewDecoder(r.Body).Decode(v)
}

// getID reads the {id} part of the URL, for example /api/admin/teachers/5
func getID(r *http.Request) int {
	id, _ := strconv.Atoi(r.PathValue("id"))
	return id
}

// grade converts marks (out of 100) to letter grade and grade point (Bangladesh system)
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

// gpa is the average grade point. If the student failed any subject the GPA is 0.
func gpa(points []float64) float64 {
	if len(points) == 0 {
		return 0
	}
	total := 0.0
	for _, p := range points {
		if p == 0 {
			return 0
		}
		total += p
	}
	return float64(int(total/float64(len(points))*100)) / 100 // keep 2 decimals
}

func gpaToGrade(g float64) string {
	switch {
	case g >= 5:
		return "A+"
	case g >= 4:
		return "A"
	case g >= 3.5:
		return "A-"
	case g >= 3:
		return "B"
	case g >= 2:
		return "C"
	case g >= 1:
		return "D"
	}
	return "F"
}

func getEnv(key, defaultValue string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultValue
}

// loadEnvFile reads KEY=VALUE lines from .env so we don't have to export them by hand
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
