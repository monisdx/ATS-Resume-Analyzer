package main

import (
	// "context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/monisdx/ATS-Resume-Analyzer/server/database"
	"github.com/monisdx/ATS-Resume-Analyzer/server/models"
	"github.com/monisdx/ATS-Resume-Analyzer/server/routes"
	// "go.mongodb.org/mongo-driver/mongo"
)

func main() {
	
	router := gin.Default()

	router.GET("/hello", func(c *gin.Context){
       c.String(200, "hello ats-resume-analyzer")
	})

	err := godotenv.Load(".env")
	if err != nil {
		log.Println("Warning: unable to find .env file")
	}

	allowedOrigins := os.Getenv("ALLOWED_ORIGINS")

	var origins []string
	if allowedOrigins != "" {
		origins = strings.Split(allowedOrigins, ",")
		for i := range origins {
			origins[i] = strings.TrimSpace(origins[i])
			log.Println("Allowed Origin:", origins[i])
		}
	} else {
		origins = []string{"http://localhost:5173"}
		log.Println("Allowed Origin: http://localhost:5173")
	}

	config := cors.Config{}
	config.AllowOrigins = origins
	config.AllowMethods = []string{"GET", "POST", "PATCH", "PUT", "DELETE", "OPTIONS"}
	//config.AllowHeaders = []string{"Origin", "Content-Type", "Accept", "Authorization"}
	config.AllowHeaders = []string{"Origin", "Content-Type", "Authorization"}
	config.ExposeHeaders = []string{"Content-Length"}
	config.AllowCredentials = true
	config.MaxAge = 12 * time.Hour

	router.Use(cors.New(config))
	router.Use(gin.Logger())

	db := database.Connect()
	sqlDB, err := db.DB()

	if err != nil {
		log.Fatalf("failed to get sql.DB: %v",err)
	}

	defer sqlDB.Close()

	if err := db.AutoMigrate(&models.User{}); err != nil {
		log.Fatalf("failed to migrate database: %v", err)
	}

	// routes.SetProtectedRoutes(router, db)
	routes.SetUnprotectedRoutes(router,db)


	if err := router.Run(":8080"); err != nil {
		fmt.Println("server failed", err)
	}

}