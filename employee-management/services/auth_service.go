package services

import (
    "employee-management/models"
    "employee-management/pkg"
    "fmt"
    "os"
    "time"

    "github.com/golang-jwt/jwt/v5"
    "golang.org/x/crypto/bcrypt"
)

type AuthServiceImpl struct {
    logger pkg.Logger
}

func NewAuthService(logger pkg.Logger) pkg.AuthService {
    return &AuthServiceImpl{
        logger: logger,
    }
}

func (a *AuthServiceImpl) getJWTSecret() string {
    secret := os.Getenv("JWT_SECRET")
    if secret == "" {
        secret = "your-super-secret-jwt-key-change-in-production"
    }
    return secret
}

func (a *AuthServiceImpl) GenerateJWT(claims models.JWTClaims) (string, error) {
    tokenClaims := jwt.MapClaims{
        "user_id":     claims.UserID,
        "employee_id": claims.EmployeeID,
        "email":       claims.Email,
        "department":  claims.Department,
        "position":    claims.Position,
        "exp":         time.Now().Add(time.Hour * 24).Unix(), // 24 hours
        "iat":         time.Now().Unix(),
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, tokenClaims)
    tokenString, err := token.SignedString([]byte(a.getJWTSecret()))
    if err != nil {
        a.logger.Error("Error generating JWT token: %v", err)
        return "", err
    }

    return tokenString, nil
}

func (a *AuthServiceImpl) VerifyJWT(tokenString string) (bool, jwt.MapClaims, error) {
    token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
        if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
            return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
        }
        return []byte(a.getJWTSecret()), nil
    })

    if err != nil {
        a.logger.Error("Error parsing JWT token: %v", err)
        return false, nil, err
    }

    if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
        return true, claims, nil
    }

    return false, nil, fmt.Errorf("invalid token")
}

func (a *AuthServiceImpl) HashPassword(password string) (string, error) {
    hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
    if err != nil {
        a.logger.Error("Error hashing password: %v", err)
        return "", err
    }
    return string(hashedPassword), nil
}

func (a *AuthServiceImpl) ComparePassword(hashedPassword, password string) error {
    return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
}