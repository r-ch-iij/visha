package module

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type AuthModule struct {
	secret []byte
	ttl    time.Duration
}

type Claims struct {
	UserID   uint   `json:"uid"`
	Role     string `json:"role"`
	Name     string `json:"name"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

func NewAuthModule(secret string, ttlHours int) *AuthModule {
	return &AuthModule{
		secret: []byte(secret),
		ttl:    time.Duration(ttlHours) * time.Hour,
	}
}

func (a *AuthModule) Issue(userID uint, role, name, username string) (string, error) {
	claims := Claims{
		UserID:   userID,
		Role:     role,
		Name:     name,
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(a.ttl)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(a.secret)
}

func (a *AuthModule) Verify(tokenStr string) (*Claims, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return a.secret, nil
	})
	if err != nil {
		return nil, err
	}
	if !token.Valid {
		return nil, errors.New("invalid token")
	}
	return claims, nil
}
