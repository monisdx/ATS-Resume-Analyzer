package utils

import (
	"errors"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/monisdx/ATS-Resume-Analyzer/server/models"
)

type SignedDetails struct {
	Email     string
	Name      string
	UserId    uint
	jwt.RegisteredClaims
}



func GenerateJWT(user models.User) (string, error) {
	var SecretKey = os.Getenv("SECRET_KEY")
	if SecretKey == "" {
		return "", errors.New("JWT_SECRET is not set")
	}

	claims := &SignedDetails{
		UserId:  user.ID,
		Email:   user.Email,
		Name:    user.Name,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "monis",
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString([]byte(SecretKey))

	if err != nil{
		return "",err
	}

	return signedToken , nil;
}

func GetAccessToken(c *gin.Context)(string, error){
	
	authHeader := c.Request.Header.Get("Authorization")

	if authHeader ==""{
		return "", errors.New("Authorization header is required")
	}

	tokenString := authHeader[len("Bearer "):]

	if tokenString == ""{
		return "", errors.New("Bearer token is required")
	}

	return tokenString, nil

}

func ValidateToken(tokenString string)(*SignedDetails, error)  {
	var SecretKey = os.Getenv("SECRET_KEY")
    
	claims := &SignedDetails{}

	token, err := jwt.ParseWithClaims(tokenString, claims,func(token *jwt.Token)(interface{}, error){
		return []byte(SecretKey), nil
	})

	if err!=nil{
		return nil, err
	}

	if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
		return nil, err
	}
	
	if claims.ExpiresAt.Time.Before(time.Now()){
		return nil, errors.New("token has expired")
	}

	return claims, nil
}