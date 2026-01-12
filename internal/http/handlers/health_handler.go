package handlers

import (
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
	"cron-service/internal/logger"
)

type HealthHandler struct {
	db        *sql.DB
	scheduler SchedulerChecker
}

type SchedulerChecker interface {
	IsRunning() bool
}

func NewHealthHandler(db *sql.DB, scheduler SchedulerChecker) *HealthHandler {
	return &HealthHandler{
		db:        db,
		scheduler: scheduler,
	}
}

func (h *HealthHandler) Healthz(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *HealthHandler) Readyz(c *gin.Context) {
	if err := h.db.Ping(); err != nil {
		logger.Error("database health check failed", "error", err)
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unhealthy", "error": "database connection failed"})
		return
	}

	if !h.scheduler.IsRunning() {
		logger.Error("scheduler health check failed")
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unhealthy", "error": "scheduler not running"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "ready"})
}
