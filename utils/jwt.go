package utils

import (
	"time"

	"github.com/dgrijalva/jwt-go"
)

var seckey = []byte("89786756434576878")

func GenerateToken(userId uint, role string) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userId,
		"role":    role,
		"exp":     time.Now().Add(time.Hour * 24).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(seckey)
}

func ValidToken(stokenString string) (*jwt.Token, error) {
	return jwt.Parse(stokenString, func(t *jwt.Token) (interface{}, error) {
		return seckey, nil
	})
}
