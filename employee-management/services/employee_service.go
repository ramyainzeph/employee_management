package services

import (
    "employee-management/config"
    "employee-management/models"
    "employee-management/pkg"
    "fmt"

    "github.com/gin-gonic/gin"
    "github.com/golang-jwt/jwt/v5"
    "gorm.io/gorm"
)

type EmployeeInfoServiceImpl struct {
    logger pkg.Logger
}

func NewEmployeeInfoService(logger pkg.Logger) pkg.EmployeeInfoService {
    return &EmployeeInfoServiceImpl{
        logger: logger,
    }
}

func (e *EmployeeInfoServiceImpl) GetEmployeeInfoFromContext(ctx *gin.Context, claims jwt.MapClaims) (*models.Employee, error) {
    email, ok := claims["email"].(string)
    if !ok || email == "" {
        return nil, fmt.Errorf("email claim missing or invalid")
    }

    employeeID, ok := claims["employee_id"].(float64)
    if !ok {
        return nil, fmt.Errorf("employee_id claim missing or invalid")
    }

    employee, err := e.GetEmployeeByID(uint(employeeID))
    if err != nil {
        e.logger.Error("Failed to get employee by ID %d: %v", uint(employeeID), err)
        return nil, err
    }

    return employee, nil
}

func (e *EmployeeInfoServiceImpl) GetEmployeeByID(id uint) (*models.Employee, error) {
    var employee models.Employee
    if err := config.DB.Preload("EmployeeDetails").First(&employee, id).Error; err != nil {
        if err == gorm.ErrRecordNotFound {
            return nil, fmt.Errorf("employee not found")
        }
        return nil, err
    }
    return &employee, nil
}

func (e *EmployeeInfoServiceImpl) GetEmployeeByEmail(email string) (*models.Employee, error) {
    var employee models.Employee
    if err := config.DB.Preload("EmployeeDetails").Where("email = ?", email).First(&employee).Error; err != nil {
        if err == gorm.ErrRecordNotFound {
            return nil, fmt.Errorf("employee not found")
        }
        return nil, err
    }
    return &employee, nil
}