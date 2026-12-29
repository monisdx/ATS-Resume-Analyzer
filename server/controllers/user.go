package controllers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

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

type GoogleOAuthInput struct {
	GoogleToken string `json:"googletoken" binding:"required"`
}

type googleUserInfo struct {
	Email   string `json:"email"`
	Name    string `json:"name"`
	Picture string `json:"picture"`
}

func GoogleOAuth(db *gorm.DB) gin.HandlerFunc {
	httpClient := &http.Client{Timeout: 10 * time.Second}

	return func(c *gin.Context) {
		var input GoogleOAuthInput
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "googletoken is required"})
			return
		}

		req, err := http.NewRequestWithContext(
			c.Request.Context(),
			http.MethodGet,
			"https://www.googleapis.com/oauth2/v3/userinfo",
			nil,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create Google request"})
			return
		}
		req.Header.Set("Authorization", "Bearer "+input.GoogleToken)

		resp, err := httpClient.Do(req)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": "Failed to reach Google"})
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid Google token"})
			return
		}

		var gUser googleUserInfo
		if err := json.NewDecoder(resp.Body).Decode(&gUser); err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": "Failed to parse Google user info"})
			return
		}

		email := strings.TrimSpace(strings.ToLower(gUser.Email))
		if email == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Google account email not found"})
			return
		}

		var user models.User
		err = db.Where("email = ?", email).First(&user).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			user = models.User{
				Name:    strings.TrimSpace(gUser.Name),
				Email:   email,
				Picture: gUser.Picture,
			}
			if err := db.Create(&user).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
				return
			}
		} else if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
			return
		} else if gUser.Picture != "" && user.Picture != gUser.Picture {
			db.Model(&user).Update("picture", gUser.Picture)
			user.Picture = gUser.Picture
		}

		tokenString, err := utils.GenerateJWT(user)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
			return
		}

		c.JSON(http.StatusOK, models.UserResponse{
			ID:      user.ID,
			Name:    user.Name,
			Email:   user.Email,
			Picture: user.Picture,
			Token:   tokenString,
		})
	}
}
