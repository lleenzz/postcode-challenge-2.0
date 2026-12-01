package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/rs/zerolog"

	"postcode-challenge/backend/internal/auth"
	"postcode-challenge/backend/internal/calc"
	"postcode-challenge/backend/internal/consultation"
	"postcode-challenge/backend/internal/corp"
	"postcode-challenge/backend/internal/demand"
	"postcode-challenge/backend/internal/health"
	"postcode-challenge/backend/internal/subscription"
	"postcode-challenge/backend/migrations"
)

func main() {
	log := zerolog.New(os.Stdout).With().Timestamp().Logger()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, log, os.Args[1:]); err != nil {
		// Connection errors can contain credentials or connection parameters.
		log.Error().Msg("API process stopped with an error")
		os.Exit(1)
	}
}

func run(ctx context.Context, log zerolog.Logger, args []string) error {
	config, err := pgxpool.ParseConfig(os.Getenv("DATABASE_URL"))
	if err != nil {
		return errors.New("invalid database configuration")
	}
	if os.Getenv("USE_RUNTIME_PASSWORD") == "1" {
		password, err := os.ReadFile(runtimePassword)
		if err != nil {
			return errors.New("runtime database credential unavailable")
		}
		config.ConnConfig.Password = string(password)
	}
	if len(args) == 1 && args[0] == "process-due" {
		pool, err := pgxpool.NewWithConfig(ctx, config)
		if err != nil {
			return err
		}
		defer pool.Close()
		domain := subscription.New(pool)
		domain.Events = demand.RecordSubscription
		err = domain.ProcessDue(ctx)
		var failures *subscription.DueFailures
		if errors.As(err, &failures) {
			log.Error().Int("failed_subscriptions", failures.Count).Msg("due subscription transactions failed")
		}
		return err
	}
	if len(args) != 0 {
		if len(args) != 1 {
			return errors.New("expected one command")
		}
		db := stdlib.OpenDB(*config.ConnConfig)
		defer func() {
			if err := db.Close(); err != nil {
				log.Warn().Msg("could not close database connection")
			}
		}()
		return runCommand(ctx, db, args[0])
	}

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return errors.New("could not initialize database pool")
	}
	defer pool.Close()

	mailer, err := auth.NewResetMailer(os.Getenv("SMTP_ADDR"), os.Getenv("SMTP_USERNAME"), os.Getenv("SMTP_PASSWORD"), os.Getenv("SMTP_FROM"), os.Getenv("PASSWORD_RESET_ORIGIN"))
	if err != nil {
		return err
	}
	reset, err := auth.NewPasswordReset(pool, os.Getenv("PASSWORD_RESET_SECRET"), mailer)
	if err != nil {
		return err
	}
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	router := chi.NewRouter()
	api := chi.NewRouter()
	api.Mount("/auth", auth.Routes(pool, reset))
	api.Mount("/profile", auth.ProfileRoutes(pool))
	api.Mount("/companies", auth.CompanyRoutes(pool))
	api.Mount("/business", corp.Routes(pool))
	domain := subscription.New(pool)
	domain.Events = demand.RecordSubscription
	domain.Attribute = demand.Attribute
	var routesErr error
	api.Group(func(r chi.Router) {
		r.Use(demand.WithVisit)
		subscription.Routes(r, domain)
		admin := auth.MountAdmin(r, pool)
		demand.Routes(r, admin, pool)
		routesErr = calc.Routes(r, admin, pool)
		if routesErr == nil {
			routesErr = consultation.Routes(r, pool, domain, os.Getenv("CONSULTATION_AI_ENABLED") == "1", log)
		}
	})
	if routesErr != nil {
		return fmt.Errorf("initialize API routes: %w", routesErr)
	}
	auth.SetAPIRouteErrors(api)
	router.Mount("/api/v1", api)
	router.Mount("/api", api)
	router.Mount("/", health.Router(pool.Ping))
	jobsCtx, stopJobs := context.WithCancel(ctx)
	var jobs sync.WaitGroup
	defer func() { stopJobs(); jobs.Wait() }()
	if reset != nil {
		jobs.Go(func() {
			reset.Run(jobsCtx, func() { log.Error().Msg("password reset delivery failed") })
		})
	}
	jobs.Go(func() {
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-jobsCtx.Done():
				return
			case now := <-ticker.C:
				if err := domain.ProcessDue(jobsCtx); err != nil && jobsCtx.Err() == nil {
					var failures *subscription.DueFailures
					if errors.As(err, &failures) {
						log.Error().Int("failed_subscriptions", failures.Count).Msg("due subscription transactions failed")
					} else {
						log.Error().Msg("subscription processing failed")
					}
				}
				if err := demand.PurgeExpiredPreorders(jobsCtx, pool, now); err != nil && jobsCtx.Err() == nil {
					log.Error().Msg("preorder cleanup failed")
				}
			}
		}
	})
	server := &http.Server{
		Addr:              addr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return errors.New("could not bind HTTP listener")
	}
	log.Info().Msg("HTTP server started")
	serverError := make(chan error, 1)
	go func() {
		serverError <- server.Serve(listener)
	}()
	select {
	case err := <-serverError:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return errors.New("HTTP server stopped unexpectedly")
		}
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdown); err != nil {
			return errors.New("HTTP shutdown timed out")
		}
		log.Info().Msg("HTTP server stopped")
	}
	return nil
}

func runCommand(ctx context.Context, db *sql.DB, command string) error {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	provider, err := goose.NewProvider(goose.DialectPostgres, db, migrations.Files)
	if err != nil {
		return errors.New("could not initialize migrations")
	}
	switch command {
	case "migrate":
		_, err = provider.Up(ctx)
		if err == nil {
			err = configureRole(ctx, db)
		}
	case "migrate-down":
		_, err = provider.Down(ctx)
	case "seed":
		password := os.Getenv("DEMO_PASSWORD")
		if password == "" {
			return errors.New("DEMO_PASSWORD is required to seed demo accounts")
		}
		err = auth.SeedDemo(ctx, db, password)
		if err == nil {
			err = subscription.Seed(ctx, db)
		}
	default:
		return errors.New("unknown command")
	}
	if err != nil {
		return fmt.Errorf("database command %s failed", command)
	}
	return nil
}
