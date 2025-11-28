package utils

import (
	"time"

	"github.com/golang-jwt/jwt/v4"
)

var JWT_SECRET = []byte("SUPER_SECRET_KEY") // later from .env file

func GenerateToken(userID int) (string, error) {
	claims := jwt.MapClaims{
		"sub": userID,
		"exp": time.Now().Add(24 * time.Hour).Unix(),
		"iat": time.Now().Unix(),
		"iss": "student-gin-api",
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString(JWT_SECRET)
	return signedToken, err
}
