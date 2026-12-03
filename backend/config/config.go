// Package config loads application settings from environment variables
// (and from a local .env file, if present, for convenient development).
package config

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Env                 string
	Port                string
	DatabaseURL         string
	FrontendDir         string
	UploadDir           string
	MigrationsDir       string
	SeedDir             string
	SeedDemoData        bool
	AdminUsername       string
	AdminPassword       string
	AdminFullName       string
	CookieSecure        bool
	SessionTTL          time.Duration
	AllowedOrigins      []string
	TrustProxy          bool
	MaxUploadMB         int64
	DBMaxConns          int
	CurrentSession      int
	DemoStudentPassword string
	DemoTeacherPassword string
}

// Load reads configuration. Values already set in the environment win over .env.
func Load() Config {
	loadDotEnv(".env")
	loadDotEnv("../.env")

	return Config{
		Env:                 get("APP_ENV", "development"),
		Port:                get("PORT", "8080"),
		DatabaseURL:         get("DATABASE_URL", "postgres://school:school@localhost:5432/school_db?sslmode=disable"),
		FrontendDir:         get("FRONTEND_DIR", "../frontend"),
		UploadDir:           get("UPLOAD_DIR", "./uploads"),
		MigrationsDir:       get("MIGRATIONS_DIR", "../database/migrations"),
		SeedDir:             get("SEED_DIR", "../database/seed"),
		SeedDemoData:        getBool("SEED_DEMO_DATA", true),
		AdminUsername:       get("ADMIN_USERNAME", "admin"),
		AdminPassword:       get("ADMIN_PASSWORD", ""),
		AdminFullName:       get("ADMIN_FULL_NAME", "Site Administrator"),
		CookieSecure:        getBool("COOKIE_SECURE", false),
		SessionTTL:          time.Duration(getInt("SESSION_TTL_HOURS", 12)) * time.Hour,
		AllowedOrigins:      splitList(get("ALLOWED_ORIGINS", "")),
		TrustProxy:          getBool("TRUST_PROXY", false),
		MaxUploadMB:         int64(getInt("MAX_UPLOAD_MB", 10)),
		DBMaxConns:          getInt("DB_MAX_CONNS", 15),
		CurrentSession:      getInt("CURRENT_SESSION", 0), // 0 = latest session found in the database,
		DemoStudentPassword: get("DEMO_STUDENT_PASSWORD", "student123"),
		DemoTeacherPassword: get("DEMO_TEACHER_PASSWORD", "teacher123"),
	}
}

func (c Config) IsProduction() bool { return c.Env == "production" }

func get(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && strings.TrimSpace(v) != "" {
		return strings.TrimSpace(v)
	}
	return def
}

func getBool(key string, def bool) bool {
	v, err := strconv.ParseBool(get(key, strconv.FormatBool(def)))
	if err != nil {
		return def
	}
	return v
}

func getInt(key string, def int) int {
	v, err := strconv.Atoi(get(key, strconv.Itoa(def)))
	if err != nil || v <= 0 {
		return def
	}
	return v
}

func splitList(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// loadDotEnv sets KEY=VALUE pairs from a file without overriding real env vars.
func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.Trim(strings.TrimSpace(v), `"'`)
		if _, exists := os.LookupEnv(k); !exists {
			os.Setenv(k, v)
		}
	}
}
