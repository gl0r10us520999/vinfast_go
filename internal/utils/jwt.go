package utils

import (
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	AdminID  int    `json:"admin_id"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

func getJWTSecret() []byte {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		panic("JWT_SECRET is not set")
	}
	return []byte(secret)
}
func GenerateJWTToken(
	adminID int,
	username string,
) (string, error) {
	expirationTime := time.Now().Add(
		24 * time.Hour,
	)
	claims := &Claims{
		AdminID:  adminID,
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(
				expirationTime,
			),
			IssuedAt: jwt.NewNumericDate(
				time.Now(),
			),
			Issuer: "vinfasttohuu3s",
		},
	}
	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		claims,
	)
	return token.SignedString(
		getJWTSecret(),
	)
}
func ValidateJWTToken(
	tokenString string,
) (*Claims, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf(
					"unexpected signing method: %v",
					token.Header["alg"],
				)
			}
			return getJWTSecret(), nil
		},
	)
	if err != nil {
		return nil, err
	}
	if !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}
	if claims.Issuer != "vinfasttohuu3s" {
		return nil, fmt.Errorf("invalid issuer")
	}
	if claims.AdminID == 0 {
		return nil, fmt.Errorf("invalid admin id")
	}
	if claims.Username == "" {
		return nil, fmt.Errorf("invalid username")
	}
	return claims, nil
}
