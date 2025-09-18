package pkg

import (
    "employee-management/models"
    "github.com/gin-gonic/gin"
    "github.com/golang-jwt/jwt/v5"
)

type AuthService interface {
    GenerateJWT(claims models.JWTClaims) (string, error)
    VerifyJWT(tokenString string) (bool, jwt.MapClaims, error)
    HashPassword(password string) (string, error)
    ComparePassword(hashedPassword, password string) error
}

type EmployeeInfoService interface {
    GetEmployeeInfoFromContext(ctx *gin.Context, claims jwt.MapClaims) (*models.Employee, error)
    GetEmployeeByID(id uint) (*models.Employee, error)
    GetEmployeeByEmail(email string) (*models.Employee, error)
}