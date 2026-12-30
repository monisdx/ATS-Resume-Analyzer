package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/monisdx/ATS-Resume-Analyzer/server/utils"
)

func AuthMiddleWare(c *gin.Context) {
	token, err := utils.GetAccessToken(c)

	if err!=nil{
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		c.Abort()
		return
	}

	if token == ""{
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no token provided"})
		c.Abort()
		return
	}
    
	claims, err := utils.ValidateToken(token)

	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error":"invalid token"})
		c.Abort()
		return
	}

	c.Set("userId", claims.UserId)
	c.Next()
}