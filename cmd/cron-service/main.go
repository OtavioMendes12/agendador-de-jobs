package main

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"cron-service/internal/config"
	httphandler "cron-service/internal/http"
	"cron-service/internal/http/handlers"
	"cron-service/internal/logger"
	"cron-service/internal/repository"
	"cron-service/internal/scheduler"
	"cron-service/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load config: %v\n", err)
		os.Exit(1)
	}

	logger.Init(cfg.LogLevel)
	logger.Info("starting cron-service", "port", cfg.Port, "db_type", cfg.DBType)

	db, err := repository.OpenDB(cfg.DBType, cfg.DSN())
	if err != nil {
		logger.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	if err := repository.Migrate(db, cfg.DBType); err != nil {
		logger.Error("failed to run migrations", "error", err)
		os.Exit(1)
	}
	logger.Info("migrations completed")

	jobRepo := repository.NewJobRepository(db, cfg.DBType)
	execRepo := repository.NewExecutionRepository(db, cfg.DBType)

	sched := scheduler.New(execRepo)

	enabledJobs, err := jobRepo.GetEnabledJobs()
	if err != nil {
		logger.Error("failed to load enabled jobs", "error", err)
		os.Exit(1)
	}

	for _, job := range enabledJobs {
		if err := sched.AddJob(job); err != nil {
			logger.Error("failed to schedule job", "error", err, "job_id", job.ID)
		}
	}
	logger.Info("loaded jobs into scheduler", "count", len(enabledJobs))

	jobService := service.NewJobService(jobRepo, sched)
	executionService := service.NewExecutionService(execRepo)
	healthHandler := handlers.NewHealthHandler(db, sched)

	router := httphandler.SetupRouter(cfg, jobService, executionService, healthHandler)

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: router,
	}

	go func() {
		logger.Info("server starting", "address", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server failed", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down server")

	ctx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()

	sched.Stop()
	logger.Info("scheduler stopped, waiting for running jobs to finish")

	time.Sleep(2 * time.Second)

	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("server forced to shutdown", "error", err)
	}

	logger.Info("server stopped")
}
