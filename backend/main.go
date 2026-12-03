// Command server runs the St. Joseph's High School website backend:
// a REST API (Go standard library) backed by PostgreSQL, which also serves
// the HTML/CSS/JavaScript frontend and uploaded files.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/stjoseph-khulna/school-website/backend/config"
	"github.com/stjoseph-khulna/school-website/backend/database"
	"github.com/stjoseph-khulna/school-website/backend/handlers"
	"github.com/stjoseph-khulna/school-website/backend/routes"
	"github.com/stjoseph-khulna/school-website/backend/services"
)

func main() {
	cfg := config.Load()

	var logHandler slog.Handler = slog.NewTextHandler(os.Stdout, nil)
	if cfg.IsProduction() {
		logHandler = slog.NewJSONHandler(os.Stdout, nil)
	}
	slog.SetDefault(slog.New(logHandler))

	if err := run(cfg); err != nil {
		slog.Error("fatal", "error", err)
		os.Exit(1)
	}
}

func run(cfg config.Config) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := database.Open(cfg.DatabaseURL, cfg.DBMaxConns)
	if err != nil {
		return err
	}
	defer db.Close()
	slog.Info("connected to PostgreSQL")

	if err := database.Migrate(ctx, db, cfg.MigrationsDir, "migration"); err != nil {
		return err
	}
	if cfg.SeedDemoData {
		if err := database.Migrate(ctx, db, cfg.SeedDir, "seed"); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(cfg.UploadDir, 0o755); err != nil {
		return err
	}

	h := handlers.New(cfg, db)
	if h.Session == 0 { // CURRENT_SESSION not set: use the latest session in the database
		if h.Session, err = h.Results.LatestSession(ctx, time.Now().Year()); err != nil {
			return err
		}
	}
	slog.Info("academic session", "year", h.Session)
	if cfg.SeedDemoData {
		if err := setDemoPasswords(ctx, h, cfg); err != nil {
			return err
		}
	}
	if err := h.Auth.EnsureInitialAdmin(ctx, cfg.AdminUsername, cfg.AdminPassword, cfg.AdminFullName); err != nil {
		return err
	}
	h.Auth.StartSessionCleanup(ctx)

	go func() { // hourly cleanup of expired teacher/student sessions
		for range time.Tick(time.Hour) {
			_ = h.Portal.Portal.DeleteExpired(context.Background())
		}
	}()

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           routes.New(h),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       60 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	errCh := make(chan error, 1)
	go func() {
		slog.Info("server listening", "url", "http://localhost:"+cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}
	slog.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

// setDemoPasswords gives demo students/teachers that have no password a known
// demo password, hashed once with bcrypt. Change or disable for real use.
func setDemoPasswords(ctx context.Context, h *handlers.Handler, cfg config.Config) error {
	sHash, err := services.HashPassword(cfg.DemoStudentPassword)
	if err != nil {
		return err
	}
	tHash, err := services.HashPassword(cfg.DemoTeacherPassword)
	if err != nil {
		return err
	}
	s, t, err := h.Portal.Portal.SetDemoPasswords(ctx, sHash, tHash)
	if err == nil && (s > 0 || t > 0) {
		slog.Warn("demo passwords set — change them before real use", "students", s, "teachers", t)
	}
	return err
}
