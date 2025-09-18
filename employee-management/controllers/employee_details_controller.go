package controllers

import (
    "fmt"
    "net/http"
    "strconv"

    "employee-management/config"
    "employee-management/models"
    "employee-management/utils"

    "github.com/gin-gonic/gin"
    "gorm.io/gorm"
)

type EmployeeDetailsController struct{}

// CreateEmployeeDetails godoc
// @Summary Create employee reporting relationship
// @Description Create a new employee reporting relationship
// @Tags employee-details
// @Accept json
// @Produce json
// @Param details body models.EmployeeDetailsRequest true "Employee details data"
// @Success 201 {object} utils.APIResponse{data=models.EmployeeDetailsResponse}
// @Failure 400 {object} utils.APIResponse
// @Failure 500 {object} utils.APIResponse
// @Router /api/v1/employee-details [post]
func (edc *EmployeeDetailsController) CreateEmployeeDetails(c *gin.Context) {
    var req models.EmployeeDetailsRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err.Error())
        return
    }

    var employee models.Employee
    if err := config.DB.First(&employee, req.EmployeeID).Error; err != nil {
        utils.ErrorResponse(c, http.StatusBadRequest, "Employee not found", err.Error())
        return
    }

    if req.ReportingTo != nil {
        var manager models.Employee
        if err := config.DB.First(&manager, *req.ReportingTo).Error; err != nil {
            utils.ErrorResponse(c, http.StatusBadRequest, "Manager not found", err.Error())
            return
        }
    }

    hierarchyPath := fmt.Sprintf("%d", req.EmployeeID)
    if req.ReportingTo != nil {
        var managerDetails models.EmployeeDetails
        if err := config.DB.Where("employee_id = ? AND is_active = ?", *req.ReportingTo, true).
            First(&managerDetails).Error; err == nil {
            hierarchyPath = managerDetails.HierarchyPath + "," + hierarchyPath
        } else {
            hierarchyPath = fmt.Sprintf("%d,%s", *req.ReportingTo, hierarchyPath)
        }
    }

    employeeDetails := models.EmployeeDetails{
        EmployeeID:    req.EmployeeID,
        ReportingTo:   req.ReportingTo,
        Level:         req.Level,
        HierarchyPath: hierarchyPath,
    }

    if err := config.DB.Create(&employeeDetails).Error; err != nil {
        utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to create employee details", err.Error())
        return
    }

    config.DB.Preload("Employee").Preload("Manager").First(&employeeDetails, employeeDetails.ID)

    response := models.EmployeeDetailsResponse{
        ID:           employeeDetails.ID,
        EmployeeID:   employeeDetails.EmployeeID,
        ReportingTo:  employeeDetails.ReportingTo,
        Level:        employeeDetails.Level,
        HierarchyPath: employeeDetails.HierarchyPath,
        CreatedAt:    employeeDetails.CreatedAt,
        UpdatedAt:    employeeDetails.UpdatedAt,
    }

    utils.SuccessResponse(c, http.StatusCreated, "Employee details created successfully", response)
}

// GetEmployeeHierarchy godoc
// @Summary Get employee hierarchy
// @Description Get the complete organizational hierarchy
// @Tags employee-details
// @Accept json
// @Produce json
// @Success 200 {object} utils.APIResponse{data=[]models.HierarchyResponse}
// @Failure 500 {object} utils.APIResponse
// @Router /api/v1/employee-details/hierarchy [get]
func (edc *EmployeeDetailsController) GetEmployeeHierarchy(c *gin.Context) {
    var employeeDetails []models.EmployeeDetails
    if err := config.DB.Preload("Employee").Preload("Manager").
        Where("is_active = ?", true).
        Find(&employeeDetails).Error; err != nil {
        utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch employee hierarchy", err.Error())
        return
    }

    hierarchyMap := make(map[uint][]models.EmployeeDetails)
    var roots []models.EmployeeDetails

    for _, detail := range employeeDetails {
        if detail.ReportingTo == nil {
            roots = append(roots, detail)
        } else {
            hierarchyMap[*detail.ReportingTo] = append(hierarchyMap[*detail.ReportingTo], detail)
        }
    }

    var hierarchy []models.HierarchyResponse
    for _, root := range roots {
        hierarchyResp := buildHierarchyResponse(root, hierarchyMap, 1)
        hierarchy = append(hierarchy, hierarchyResp)
    }

    utils.SuccessResponse(c, http.StatusOK, "Employee hierarchy retrieved successfully", hierarchy)
}

func buildHierarchyResponse(detail models.EmployeeDetails, hierarchyMap map[uint][]models.EmployeeDetails, level int) models.HierarchyResponse {
    empResp := models.EmployeeResponse{
        ID:         detail.Employee.ID,
        Name:       detail.Employee.Name,
        DOB:        detail.Employee.DOB,
        CreatedAt:  detail.Employee.CreatedAt,
        UpdatedAt:  detail.Employee.UpdatedAt,
    }

    hierarchyResp := models.HierarchyResponse{
        Employee: empResp,
        Level:    level,
    }

    if subordinates, exists := hierarchyMap[detail.EmployeeID]; exists {
        for _, subordinate := range subordinates {
            subResp := buildHierarchyResponse(subordinate, hierarchyMap, level+1)
            hierarchyResp.Subordinates = append(hierarchyResp.Subordinates, subResp)
        }
    }

    return hierarchyResp
}

// GetEmployeeSubordinates godoc
// @Summary Get employee subordinates
// @Description Get all subordinates of a specific employee
// @Tags employee-details
// @Accept json
// @Produce json
// @Param id path int true "Employee ID"
// @Success 200 {object} utils.APIResponse{data=[]models.EmployeeDetailsResponse}
// @Failure 404 {object} utils.APIResponse
// @Failure 500 {object} utils.APIResponse
// @Router /api/v1/employee-details/subordinates/{id} [get]
func (edc *EmployeeDetailsController) GetEmployeeSubordinates(c *gin.Context) {
    id, err := strconv.ParseUint(c.Param("id"), 10, 32)
    if err != nil {
        utils.ErrorResponse(c, http.StatusBadRequest, "Invalid employee ID", err.Error())
        return
    }

    var subordinates []models.EmployeeDetails
    if err := config.DB.Preload("Employee").
        Where("reporting_to = ? AND is_active = ?", id, true).
        Find(&subordinates).Error; err != nil {
        utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch subordinates", err.Error())
        return
    }

    var response []models.EmployeeDetailsResponse
    for _, sub := range subordinates {
        empResp := &models.EmployeeResponse{
            ID:         sub.Employee.ID,
            Name:       sub.Employee.Name,
            DOB:        sub.Employee.DOB,
            CreatedAt:  sub.Employee.CreatedAt,
            UpdatedAt:  sub.Employee.UpdatedAt,
        }

        response = append(response, models.EmployeeDetailsResponse{
            ID:           sub.ID,
            EmployeeID:   sub.EmployeeID,
            ReportingTo:  sub.ReportingTo,
            Level:        sub.Level,
            HierarchyPath: sub.HierarchyPath,
            CreatedAt:    sub.CreatedAt,
            UpdatedAt:    sub.UpdatedAt,
            Employee:     empResp,
        })
    }

    utils.SuccessResponse(c, http.StatusOK, "Subordinates retrieved successfully", response)
}

// UpdateEmployeeDetails godoc
// @Summary Update employee details
// @Description Update employee reporting relationship
// @Tags employee-details
// @Accept json
// @Produce json
// @Param id path int true "Employee Details ID"
// @Param details body models.EmployeeDetailsRequest true "Employee details data"
// @Success 200 {object} utils.APIResponse{data=models.EmployeeDetailsResponse}
// @Failure 400 {object} utils.APIResponse
// @Failure 404 {object} utils.APIResponse
// @Failure 500 {object} utils.APIResponse
// @Router /api/v1/employee-details/{id} [put]
func (edc *EmployeeDetailsController) UpdateEmployeeDetails(c *gin.Context) {
    id, err := strconv.ParseUint(c.Param("id"), 10, 32)
    if err != nil {
        utils.ErrorResponse(c, http.StatusBadRequest, "Invalid employee details ID", err.Error())
        return
    }

    var req models.EmployeeDetailsRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err.Error())
        return
    }

    var employeeDetails models.EmployeeDetails
    if err := config.DB.First(&employeeDetails, id).Error; err != nil {
        if err == gorm.ErrRecordNotFound {
            utils.ErrorResponse(c, http.StatusNotFound, "Employee details not found", "")
            return
        }
        utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch employee details", err.Error())
        return
    }

    if employeeDetails.ReportingTo != req.ReportingTo {
        hierarchyPath := fmt.Sprintf("%d", req.EmployeeID)
        if req.ReportingTo != nil {
            var managerDetails models.EmployeeDetails
            if err := config.DB.Where("employee_id = ? AND is_active = ?", *req.ReportingTo, true).
                First(&managerDetails).Error; err == nil {
                hierarchyPath = managerDetails.HierarchyPath + "," + hierarchyPath
            } else {
                hierarchyPath = fmt.Sprintf("%d,%s", *req.ReportingTo, hierarchyPath)
            }
        }
        employeeDetails.HierarchyPath = hierarchyPath
    }

    employeeDetails.EmployeeID = req.EmployeeID
    employeeDetails.ReportingTo = req.ReportingTo
    employeeDetails.Level = req.Level

    if err := config.DB.Save(&employeeDetails).Error; err != nil {
        utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update employee details", err.Error())
        return
    }

    response := models.EmployeeDetailsResponse{
        ID:           employeeDetails.ID,
        EmployeeID:   employeeDetails.EmployeeID,
        ReportingTo:  employeeDetails.ReportingTo,
        Level:        employeeDetails.Level,
        HierarchyPath: employeeDetails.HierarchyPath,
        CreatedAt:    employeeDetails.CreatedAt,
        UpdatedAt:    employeeDetails.UpdatedAt,
    }

    utils.SuccessResponse(c, http.StatusOK, "Employee details updated successfully", response)
}