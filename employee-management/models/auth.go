package models

import (
    "time"
    "gorm.io/gorm"
)

type User struct {
    ID          uint           `json:"id" gorm:"primaryKey;autoIncrement" example:"1"`
    EmployeeID  uint           `json:"employee_id" gorm:"unique;not null" example:"1"`
    Email       string         `json:"email" gorm:"unique;not null;size:100" example:"john.doe@company.com"`
    Password    string         `json:"-" gorm:"not null;size:255"`
    IsActive    bool           `json:"is_active" gorm:"default:true" example:"true"`
    LastLoginAt *time.Time     `json:"last_login_at"`
    CreatedAt   time.Time      `json:"created_at"`
    UpdatedAt   time.Time      `json:"updated_at"`
    DeletedAt   gorm.DeletedAt `json:"deleted_at" gorm:"index"`
    
    Employee Employee `json:"employee,omitempty" gorm:"foreignKey:EmployeeID"`
}

func (User) TableName() string {
    return "users"
}

type LoginRequest struct {
    Email    string `json:"email" binding:"required,email" example:"john.doe@company.com"`
    Password string `json:"password" binding:"required,min=6" example:"password123"`
}

type RegisterRequest struct {
    EmployeeID uint   `json:"employee_id" binding:"required" example:"1"`
    Email      string `json:"email" binding:"required,email" example:"john.doe@company.com"`
    Password   string `json:"password" binding:"required,min=6" example:"password123"`
}

type LoginResponse struct {
    Token        string           `json:"token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
    RefreshToken string           `json:"refresh_token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
    User         UserResponse     `json:"user"`
    Employee     EmployeeResponse `json:"employee"`
}

type UserResponse struct {
    ID          uint      `json:"id" example:"1"`
    EmployeeID  uint      `json:"employee_id" example:"1"`
    Email       string    `json:"email" example:"john.doe@company.com"`
    IsActive    bool      `json:"is_active" example:"true"`
    LastLoginAt *time.Time `json:"last_login_at"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
}

type JWTClaims struct {
    UserID     uint   `json:"user_id"`
    EmployeeID uint   `json:"employee_id"`
    Email      string `json:"email"`
    Department string `json:"department"`
    Position   string `json:"position"`
}