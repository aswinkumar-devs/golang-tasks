package utils

import(
	"time"
	"Login-Module/config"
	"github.com/golang-jwt/jwt/v5"
)


func GenerateJWT(email string) (string, error) {
	secret := config.GetEnv("JWT_SECRET")

	claims := jwt.MapClaims{
		"email": email,
		"exp":   time.Now().Add(24 * time.Hour).Unix(), // 24 hours expiration
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	
	return token.SignedString([]byte(secret))
}