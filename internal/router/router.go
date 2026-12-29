package router

import (
	"net/http"
	"time"

	"pix2prompt-backend/internal/config"
	"pix2prompt-backend/internal/handlers"
	"pix2prompt-backend/internal/middleware"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func New(cfg config.Config, db *gorm.DB) *gin.Engine {
	gin.SetMode(cfg.GinMode)
	r := gin.New()
	r.Use(gin.Recovery(), gin.Logger(), middleware.CORSMiddleware(cfg.CORSOrigins))

	r.Static("/uploads", cfg.UploadDir)

	categoryHandler := handlers.NewCategoryHandler(db, cfg.AdminAPIKey)
	inspirationHandler := handlers.NewInspirationHandler(db, cfg.AdminAPIKey, cfg.UploadDir)
	tagHandler := handlers.NewTagHandler(db, cfg.AdminAPIKey)
	uploadHandler := handlers.NewUploadHandler(cfg.UploadDir)
	adminHandler := handlers.NewAdminHandler()

	v1 := r.Group("/api/v1")
	{
		v1.GET("/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"status":    "ok",
				"timestamp": time.Now().Format(time.RFC3339),
			})
		})

		v1.GET("/categories", categoryHandler.List)
		v1.GET("/categories/:slug", categoryHandler.GetBySlug)
		v1.GET("/inspirations", inspirationHandler.List)
		v1.GET("/inspirations/:slug", inspirationHandler.GetBySlug)
		v1.GET("/tags", tagHandler.List)

		admin := v1.Group("")
		admin.Use(middleware.RequireAdmin(cfg.AdminAPIKey))
		{
			admin.GET("/admin/verify", adminHandler.Verify)
			admin.POST("/uploads", uploadHandler.Upload)

			admin.POST("/categories", categoryHandler.Create)
			admin.PUT("/categories/:id", categoryHandler.Update)
			admin.DELETE("/categories/:id", categoryHandler.Delete)

			admin.POST("/inspirations", inspirationHandler.Create)
			admin.PUT("/inspirations/:id", inspirationHandler.Update)
			admin.DELETE("/inspirations/:id", inspirationHandler.Delete)
		}
	}

	return r
}
