package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/monisdx/ATS-Resume-Analyzer/server/controllers"
	"github.com/monisdx/ATS-Resume-Analyzer/server/middleware"
	"gorm.io/gorm"
)

func SetProtectedRoutes(router *gin.Engine, db *gorm.DB) {
	protected := router.Group("/")
	protected.Use(middleware.AuthMiddleWare)
	{
		protected.POST("/analyze-resume", controllers.AnalyzeResume(db))
	}
}
