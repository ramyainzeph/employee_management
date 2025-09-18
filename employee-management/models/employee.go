package models

import (
	"time"
)

type Employee struct {
	ID              uint              `json:"id" gorm:"primaryKey;autoIncrement" example:"1"`
	Name            string            `json:"name" gorm:"not null;size:100" example:"John Doe"`
	DOB             time.Time         `json:"dob" gorm:"not null" example:"1990-01-15T00:00:00Z"`
	CreatedAt       time.Time         `json:"created_at"`
	UpdatedAt       time.Time         `json:"updated_at"`
	EmployeeDetails []EmployeeDetails `json:"employee_details,omitempty" gorm:"foreignKey:EmployeeID"`
}

func (Employee) TableName() string {
	return "employees"
}

type EmployeeRequest struct {
	Name string    `json:"name" binding:"required,min=2,max=100" example:"John Doe"`
	DOB  time.Time `json:"dob" binding:"required" example:"1990-01-15T00:00:00Z"`
}
type EmployeeResponse struct {
	ID              uint                      `json:"id" example:"1"`
	Name            string                    `json:"name" example:"John Doe"`
	DOB             time.Time                 `json:"dob" example:"1990-01-15T00:00:00Z"`
	CreatedAt       time.Time                 `json:"created_at"`
	UpdatedAt       time.Time                 `json:"updated_at"`
	EmployeeDetails []EmployeeDetailsResponse `json:"employee_details,omitempty"`
}
