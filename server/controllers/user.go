package controllers

import (
	"net/http"

	"strings"

	"github.com/gin-gonic/gin"

	"github.com/monisdx/ATS-Resume-Analyzer/server/models"
	"github.com/monisdx/ATS-Resume-Analyzer/server/utils"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func RegisterUser(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var userBody models.UserRegister

		if err := c.ShouldBindJSON(&userBody); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input data", "details": err.Error()})
			return
		}

		email := strings.TrimSpace(strings.ToLower(userBody.Email))

		var count int64
		if err := db.Model(&models.User{}).Where("email = ?", email).Count(&count).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to check user"})
			return
		}
		if count > 0 {
			c.JSON(http.StatusConflict, gin.H{"error": "User already exists"})
			return
		}

		hashPassword, err := utils.HashPassword(userBody.Password)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Unable to hash password"})
			return
		}

		user := models.User{
			Name:     strings.TrimSpace(userBody.Name),
			Email:    email,
			Password: hashPassword,
		}

		if err := db.Create(&user).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
			return
		}

		tokenString, err := utils.GenerateJWT(user)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Something went wrong"})
			return
		}

		c.JSON(http.StatusCreated, models.UserResponse{
			ID:      user.ID,
			Name:    user.Name,
			Email:   user.Email,
			Picture: user.Picture,
			Token:   tokenString,
		})
	}
}

func LoginUser(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var userLogin models.UserLogin

		if err := c.ShouldBindJSON(&userLogin); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input", "details": err.Error()})
			return
		}

		email := strings.TrimSpace(strings.ToLower(userLogin.Email))

		var foundUser models.User
		if err := db.Where("email = ?", email).First(&foundUser).Error; err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
			return
		}

		if foundUser.Password == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Please sign in with Google"})
			return
		}

		if err := bcrypt.CompareHashAndPassword([]byte(foundUser.Password), []byte(userLogin.Password)); err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
			return
		}

		tokenString, err := utils.GenerateJWT(foundUser)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
			return
		}

		c.JSON(http.StatusOK, models.UserResponse{
			ID:      foundUser.ID,
			Name:    foundUser.Name,
			Email:   foundUser.Email,
			Picture: foundUser.Picture,
			Token:   tokenString,
		})
	}
}
