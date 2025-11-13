package auth

import (
    "time"
    "github.com/golang-jwt/jwt/v5"
)

type JWTManager struct {
    SecretKey     string
    TokenDuration time.Duration
}

type Claims struct {
    UserID         int64 `json:"user_id"`
    OrganizationID int64 `json:"organization_id"`
    jwt.RegisteredClaims
}

func NewJWTManager(secret string, duration time.Duration) *JWTManager {
    return &JWTManager{SecretKey: secret, TokenDuration: duration}
}

func (manager *JWTManager) Generate(userID, organizationID int64) (string, error) {
    claims := Claims{
        UserID:         userID,
        OrganizationID: organizationID,
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(manager.TokenDuration)),
        },
    }
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString([]byte(manager.SecretKey))
}

func (manager *JWTManager) Verify(accessToken string) (*Claims, error) {
    token, err := jwt.ParseWithClaims(accessToken, &Claims{}, func(token *jwt.Token) (interface{}, error) {
        return []byte(manager.SecretKey), nil
    })
    if err != nil {
        return nil, err
    }
    claims, ok := token.Claims.(*Claims)
    if !ok {
        return nil, jwt.ErrTokenMalformed
    }
    return claims, nil
}

