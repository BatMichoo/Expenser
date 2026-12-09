package main

import (
	"context"
	"errors"
	"expenser/internal/config"
	database "expenser/internal/db"
	"expenser/internal/handlers"
	"expenser/internal/services"
	"expenser/internal/services/gemini"
	"expenser/internal/templates"
	"expenser/internal/utilities"
	"expenser/static"
	"html/template"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata" // the image has no zoneinfo; APP_TIMEZONE needs it

	"github.com/BatMichoo/theme"
	"github.com/gin-gonic/gin"
)

func main() {
	envPath, loaded, err := config.LoadDevEnv()
	if err != nil {
		log.Fatalf("Couldn't load .env.dev: %v", err)
	}
	if loaded {
		log.Printf("Loaded %s.", envPath)
	}

	cfg, err := config.LoadConfig(os.Getenv)
	if err != nil {
		log.Fatalf("Couldn't load configuration: %v", err)
	}
	// Dates and times typed in forms or read off receipts are wall-clock
	// times in the household's zone, and "today" for reminders is its day.
	time.Local = cfg.Location
	log.Printf("Time zone: %s.", cfg.Location)

	router, err := newRouter(cfg)
	if err != nil {
		log.Fatalf("Couldn't create the router: %v", err)
	}

	t := template.Must(utilities.ParseTemplates(templates.FS, templates.Patterns...))
	router.SetHTMLTemplate(t) // Tell Gin to use this template set

	db, err := database.InitDatabase(cfg)
	if err != nil {
		log.Fatalf("Couldn't initialize database: %v", err)
	}

	if err := utilities.InitI18n(); err != nil {
		log.Fatalf("Couldn't initialize i18n: %v", err)
	}

	// Asset URLs carry a version that changes on every deploy (see the asset
	// template function), so browsers may keep them for a while.
	assets := router.Group(utilities.StaticPrefix, func(c *gin.Context) {
		c.Header("Cache-Control", "public, max-age=86400")
	})
	assets.StaticFS("/", http.FS(static.FS))
	// The shared theme's CSS and scripts (header, sheet, toasts, light/dark).
	router.GET(theme.DefaultPrefix+"/*file", gin.WrapH(http.StripPrefix(theme.DefaultPrefix, theme.Handler())))
	// Browsers ask for /favicon.ico on pages without an icon link; without
	// this the 404 pops up as an error on the next page.
	router.StaticFileFS("/favicon.ico", "favicon.png", http.FS(static.FS))

	mailer := smtpMailer(cfg)
	if cfg.DevMode {
		log.Println("Dev mode: developer helpers (test email) are on.")
	}
	snooze := services.NewSnoozeSigner(cfg.LinkSecret)
	links := services.NewReminderLinks(cfg.AppURL, snooze, nil)
	switch {
	case links != nil:
		log.Printf("Reminder emails link to %s.", cfg.AppURL)
	case cfg.AppURL != "":
		log.Printf("APP_URL %q is not an http(s) address: reminder emails have no links.", cfg.AppURL)
	}
	if cfg.DevMode {
		log.Println("Dev mode: requests without the home server's login headers are the dev user.")
	}
	handlers.RegisterRoutes(router, handlers.Deps{
		Store:         db,
		LanDomain:     cfg.LanDomain,
		AuthURL:       cfg.AuthURL(),
		HomeServerURL: cfg.HomeServerURL(),
		ReceiptAI:     gemini.NewGeminiService(cfg.ReceiptAI.APIKey, cfg.ReceiptAI.Models()...),
		Snooze:        snooze,
		Mailer:        mailer,
		Links:         links,
		DevMode:       cfg.DevMode,
	})

	schedulerCtx, stopScheduler := context.WithCancel(context.Background())
	schedulerDone := make(chan struct{})
	reminderScheduler := services.NewReminderScheduler(db, reminderNotifier(mailer, links), cfg.ReminderCheckInterval, cfg.ReminderHours)
	go func() {
		reminderScheduler.Run(schedulerCtx)
		close(schedulerDone)
	}()

	// --- Start the server ---
	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
	}
	go func() {
		log.Printf("Server starting on port %s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	// Let requests in flight finish (a deploy restarts the container), within
	// Docker's 10 second stop timeout.
	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("Server shutdown: %v", err)
	}
	stopScheduler()
	<-schedulerDone
	if err := db.Close(); err != nil {
		log.Printf("Closing database: %v", err)
	}
}

// shutdownTimeout is how long requests in flight get to finish on shutdown.
const shutdownTimeout = 8 * time.Second

// smtpMailer is the mail sender, or services.NoMailer when SMTP isn't
// configured.
func smtpMailer(cfg *config.Config) services.Mailer {
	smtpCfg := services.SMTPConfig{
		Host:     cfg.SMTP.Host,
		Port:     cfg.SMTP.Port,
		User:     cfg.SMTP.User,
		Password: cfg.SMTP.Password,
		From:     cfg.SMTP.From,
	}
	if !smtpCfg.Configured() {
		return services.NoMailer{}
	}
	log.Printf("Email is sent via %s:%s.", smtpCfg.Host, smtpCfg.Port)
	return services.NewSMTPMailer(smtpCfg)
}

// reminderNotifier emails reminders when there is a mailer; otherwise they
// are only written to the log (development, CI).
func reminderNotifier(mailer services.Mailer, links *services.ReminderLinkBuilder) services.Notifier {
	if _, none := mailer.(services.NoMailer); none {
		log.Println("SMTP not configured: reminders are logged, not emailed.")
		return services.NewConsoleNotifier(nil)
	}
	return services.NewEmailNotifier(mailer, links)
}
