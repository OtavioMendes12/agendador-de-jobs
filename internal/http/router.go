package http

import (
	"github.com/gin-gonic/gin"
	"cron-service/internal/config"
	"cron-service/internal/http/handlers"
	"cron-service/internal/http/middleware"
	"cron-service/internal/service"
)

func SetupRouter(cfg *config.Config, jobService *service.JobService, executionService *service.ExecutionService, healthHandler *handlers.HealthHandler) *gin.Engine {
	if cfg.LogLevel == "debug" {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(gin.Recovery())

	authMiddleware := middleware.APIKeyAuth(cfg.APIKeyEnabled, cfg.APIKey)

	r.GET("/healthz", healthHandler.Healthz)
	r.GET("/readyz", healthHandler.Readyz)

	v1 := r.Group("/v1")
	v1.Use(authMiddleware)
	{
		jobHandler := handlers.NewJobHandler(jobService)
		executionHandler := handlers.NewExecutionHandler(executionService)

		v1.POST("/jobs", jobHandler.Create)
		v1.GET("/jobs", jobHandler.GetAll)
		v1.GET("/jobs/:id", jobHandler.GetByID)
		v1.PUT("/jobs/:id", jobHandler.Update)
		v1.DELETE("/jobs/:id", jobHandler.Delete)

		v1.GET("/jobs/:id/executions", executionHandler.GetByJobID)
		v1.GET("/executions/recent", executionHandler.GetRecent)
	}

	return r
}
