package models

import (
	"gorm.io/gorm"
	"time"
)

type EmployeeDetails struct {
	ID            uint           `json:"id" gorm:"primaryKey;autoIncrement" example:"1"`
	EmployeeID    uint           `json:"employee_id" gorm:"not null;index" example:"1"`
	ReportingTo   *uint          `json:"reporting_to" gorm:"index" example:"2"`
	Level         int            `json:"level" gorm:"default:1" example:"1"`
	HierarchyPath string         `json:"hierarchy_path" gorm:"size:500" example:"1,2,3"`
	StartDate     time.Time      `json:"start_date" gorm:"not null" example:"2022-03-01T00:00:00Z"`
	EndDate       *time.Time     `json:"end_date" example:"2023-03-01T00:00:00Z"`
	IsActive      bool           `json:"is_active" gorm:"default:true" example:"true"`
	Notes         string         `json:"notes" gorm:"type:text" example:"Promoted to team lead"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `json:"deleted_at" gorm:"index"`
	Employee      Employee       `json:"employee,omitempty" gorm:"foreignKey:EmployeeID"`
	Manager       *Employee      `json:"manager,omitempty" gorm:"foreignKey:ReportingTo"`
}

func (EmployeeDetails) TableName() string {
	return "employee_details"
}

type HierarchyResponse struct {
    Employee    EmployeeResponse      `json:"employee"`
    Subordinates []HierarchyResponse  `json:"subordinates,omitempty"`
    Level       int                   `json:"level"`
}

type EmployeeDetailsRequest struct {
    EmployeeID  uint       `json:"employee_id" binding:"required" example:"1"`
    ReportingTo *uint      `json:"reporting_to" example:"2"`
    Level       int        `json:"level" binding:"min=1" example:"1"`
}

type EmployeeDetailsResponse struct {
    ID           uint                 `json:"id" example:"1"`
    EmployeeID   uint                 `json:"employee_id" example:"1"`
    ReportingTo  *uint                `json:"reporting_to" example:"2"`
    Level        int                  `json:"level" example:"1"`
    HierarchyPath string              `json:"hierarchy_path" example:"1,2,3"`
    CreatedAt    time.Time            `json:"created_at"`
    UpdatedAt    time.Time            `json:"updated_at"`
    Employee     *EmployeeResponse    `json:"employee,omitempty"`
    Manager      *EmployeeResponse    `json:"manager,omitempty"`
}
