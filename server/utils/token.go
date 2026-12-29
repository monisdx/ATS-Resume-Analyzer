package utils

import (
	"errors"
	"os"
	"time"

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
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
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
	signedToken, err := token.SignedString([]byte(secret))

	if err != nil{
		return "",err
	}

	return signedToken , nil;
}