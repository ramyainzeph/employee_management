package controllers

import (
    "net/http"
    "strconv"
    "time"

    "employee-management/config"
    "employee-management/models"
    "employee-management/utils"

    "github.com/gin-gonic/gin"
    "gorm.io/gorm"
)

type EmployeeController struct{}

// CreateEmployee godoc
// @Summary Create a new employee
// @Description Create a new employee with the provided information
// @Tags employees
// @Accept json
// @Produce json
// @Param employee body models.EmployeeRequest true "Employee data"
// @Success 201 {object} utils.APIResponse{data=models.EmployeeResponse}
// @Failure 400 {object} utils.APIResponse
// @Failure 500 {object} utils.APIResponse
// @Router /api/v1/employees [post]
func (ec *EmployeeController) CreateEmployee(c *gin.Context) {
    var req models.EmployeeRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err.Error())
        return
    }

    employee := models.Employee{
        Name:       req.Name,
        DOB:        req.DOB,
    }

    if err := config.DB.Create(&employee).Error; err != nil {
        utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to create employee", err.Error())
        return
    }

    response := models.EmployeeResponse{
        ID:         employee.ID,
        Name:       employee.Name,
        DOB:        employee.DOB,
        CreatedAt:  employee.CreatedAt,
        UpdatedAt:  employee.UpdatedAt,
    }

    utils.SuccessResponse(c, http.StatusCreated, "Employee created successfully", response)
}

// GetAllEmployees godoc
// @Summary Get all employees
// @Description Retrieve all employees with pagination
// @Tags employees
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Number of items per page" default(10)
// @Success 200 {object} utils.APIResponse{data=[]models.EmployeeResponse}
// @Failure 500 {object} utils.APIResponse
// @Router /api/v1/employees [get]
func (ec *EmployeeController) GetAllEmployees(c *gin.Context) {
    page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
    limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
    offset := (page - 1) * limit

    var employees []models.Employee
    var total int64

    config.DB.Model(&models.Employee{}).Count(&total)

    if err := config.DB.Preload("EmployeeDetails").
        Offset(offset).
        Limit(limit).
        Find(&employees).Error; err != nil {
        utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch employees", err.Error())
        return
    }

    var response []models.EmployeeResponse
    for _, emp := range employees {
        var empDetails []models.EmployeeDetailsResponse
        for _, detail := range emp.EmployeeDetails {
            empDetails = append(empDetails, models.EmployeeDetailsResponse{
                ID:           detail.ID,
                EmployeeID:   detail.EmployeeID,
                ReportingTo:  detail.ReportingTo,
                Level:        detail.Level,
                HierarchyPath: detail.HierarchyPath,
                CreatedAt:    detail.CreatedAt,
                UpdatedAt:    detail.UpdatedAt,
            })
        }

        response = append(response, models.EmployeeResponse{
            ID:              emp.ID,
            Name:            emp.Name,
            DOB:             emp.DOB,
            CreatedAt:       emp.CreatedAt,
            UpdatedAt:       emp.UpdatedAt,
            EmployeeDetails: empDetails,
        })
    }

    data := map[string]interface{}{
        "employees":    response,
        "total":        total,
        "page":         page,
        "limit":        limit,
        "total_pages":  (total + int64(limit) - 1) / int64(limit),
    }

    utils.SuccessResponse(c, http.StatusOK, "Employees retrieved successfully", data)
}

// GetEmployeeByID godoc
// @Summary Get employee by ID
// @Description Retrieve a specific employee by their ID
// @Tags employees
// @Accept json
// @Produce json
// @Param id path int true "Employee ID"
// @Success 200 {object} utils.APIResponse{data=models.EmployeeResponse}
// @Failure 404 {object} utils.APIResponse
// @Failure 500 {object} utils.APIResponse
// @Router /api/v1/employees/{id} [get]
func (ec *EmployeeController) GetEmployeeByID(c *gin.Context) {
    id, err := strconv.ParseUint(c.Param("id"), 10, 32)
    if err != nil {
        utils.ErrorResponse(c, http.StatusBadRequest, "Invalid employee ID", err.Error())
        return
    }

    var employee models.Employee
    if err := config.DB.Preload("EmployeeDetails").First(&employee, id).Error; err != nil {
        if err == gorm.ErrRecordNotFound {
            utils.ErrorResponse(c, http.StatusNotFound, "Employee not found", "")
            return
        }
        utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch employee", err.Error())
        return
    }

    var empDetails []models.EmployeeDetailsResponse
    for _, detail := range employee.EmployeeDetails {
        empDetails = append(empDetails, models.EmployeeDetailsResponse{
            ID:           detail.ID,
            EmployeeID:   detail.EmployeeID,
            ReportingTo:  detail.ReportingTo,
            Level:        detail.Level,
            HierarchyPath: detail.HierarchyPath,
            CreatedAt:    detail.CreatedAt,
            UpdatedAt:    detail.UpdatedAt,
        })
    }

    response := models.EmployeeResponse{
        ID:              employee.ID,
        Name:            employee.Name,
        DOB:             employee.DOB,
        CreatedAt:       employee.CreatedAt,
        UpdatedAt:       employee.UpdatedAt,
        EmployeeDetails: empDetails,
    }

    utils.SuccessResponse(c, http.StatusOK, "Employee retrieved successfully", response)
}

// UpdateEmployee godoc
// @Summary Update employee
// @Description Update an existing employee
// @Tags employees
// @Accept json
// @Produce json
// @Param id path int true "Employee ID"
// @Param employee body models.EmployeeRequest true "Employee data"
// @Success 200 {object} utils.APIResponse{data=models.EmployeeResponse}
// @Failure 400 {object} utils.APIResponse
// @Failure 404 {object} utils.APIResponse
// @Failure 500 {object} utils.APIResponse
// @Router /api/v1/employees/{id} [put]
func (ec *EmployeeController) UpdateEmployee(c *gin.Context) {
    id, err := strconv.ParseUint(c.Param("id"), 10, 32)
    if err != nil {
        utils.ErrorResponse(c, http.StatusBadRequest, "Invalid employee ID", err.Error())
        return
    }

    var req models.EmployeeRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err.Error())
        return
    }

    var employee models.Employee
    if err := config.DB.First(&employee, id).Error; err != nil {
        if err == gorm.ErrRecordNotFound {
            utils.ErrorResponse(c, http.StatusNotFound, "Employee not found", "")
            return
        }
        utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch employee", err.Error())
        return
    }

    employee.Name = req.Name
    employee.DOB = req.DOB
    employee.UpdatedAt = time.Now()

    if err := config.DB.Save(&employee).Error; err != nil {
        utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update employee", err.Error())
        return
    }

    response := models.EmployeeResponse{
        ID:         employee.ID,
        Name:       employee.Name,
        DOB:        employee.DOB,
        CreatedAt:  employee.CreatedAt,
        UpdatedAt:  employee.UpdatedAt,
    }

    utils.SuccessResponse(c, http.StatusOK, "Employee updated successfully", response)
}

// DeleteEmployee godoc
// @Summary Delete employee
// @Description Delete an employee (soft delete)
// @Tags employees
// @Accept json
// @Produce json
// @Param id path int true "Employee ID"
// @Success 200 {object} utils.APIResponse
// @Failure 404 {object} utils.APIResponse
// @Failure 500 {object} utils.APIResponse
// @Router /api/v1/employees/{id} [delete]
func (ec *EmployeeController) DeleteEmployee(c *gin.Context) {
    id, err := strconv.ParseUint(c.Param("id"), 10, 32)
    if err != nil {
        utils.ErrorResponse(c, http.StatusBadRequest, "Invalid employee ID", err.Error())
        return
    }

    if err := config.DB.Delete(&models.Employee{}, id).Error; err != nil {
        utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to delete employee", err.Error())
        return
    }

    utils.SuccessResponse(c, http.StatusOK, "Employee deleted successfully", nil)
}