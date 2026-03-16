package utils

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"github.com/google/uuid"
)

func GenerateAccessToken(secret string, expire int64, userId uint64, username string) (string, error) {
	now := time.Now()
	jti := uuid.New().String()
	claims := jwt.MapClaims{
		"exp":      now.Add(time.Duration(expire) * time.Second).Unix(),
		"iat":      now.Unix(),
		"userId":   userId,
		"username": username,
		"jti":      jti,
	}

	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
}

func ParseJwtToken(tokenString, secretKey string) (*jwt.Token, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return []byte(secretKey), nil
	})
	if err != nil {
		return nil, err
	}
	if !token.Valid {
		return nil, jwt.ErrSignatureInvalid
	}
	return token, nil
}

func ClaimToInt64(v any) (int64, error) {
	switch value := v.(type) {
	case float64:
		return int64(value), nil
	case int64:
		return value, nil
	case int:
		return int64(value), nil
	case jsonNumber:
		return value.Int64()
	default:
		return 0, fmt.Errorf("invalid exp claim type: %T", v)
	}
}

type jsonNumber interface {
	Int64() (int64, error)
}
