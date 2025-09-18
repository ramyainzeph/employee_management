package controllers

import (
    "employee-management/config"
    "employee-management/models"
    "employee-management/pkg"
    "employee-management/utils"
    "net/http"
    "time"

    "github.com/gin-gonic/gin"
    "gorm.io/gorm"
)

type AuthController struct {
    logger      pkg.Logger
    authService pkg.AuthService
}

func NewAuthController(logger pkg.Logger, authService pkg.AuthService) *AuthController {
    return &AuthController{
        logger:      logger,
        authService: authService,
    }
}

// Register godoc
// @Summary Register a new user
// @Description Register a new user with employee association
// @Tags authentication
// @Accept json
// @Produce json
// @Param user body models.RegisterRequest true "Registration data"
// @Success 201 {object} utils.APIResponse{data=models.LoginResponse}
// @Failure 400 {object} utils.APIResponse
// @Failure 500 {object} utils.APIResponse
// @Router /api/v1/auth/register [post]
func (ac *AuthController) Register(c *gin.Context) {
    var req models.RegisterRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err.Error())
        return
    }

    var employee models.Employee
    if err := config.DB.First(&employee, req.EmployeeID).Error; err != nil {
        if err == gorm.ErrRecordNotFound {
            utils.ErrorResponse(c, http.StatusBadRequest, "Employee not found", "")
            return
        }
        utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to verify employee", err.Error())
        return
    }

    var existingUser models.User
    if err := config.DB.Where("email = ? OR employee_id = ?", req.Email, req.EmployeeID).First(&existingUser).Error; err == nil {
        utils.ErrorResponse(c, http.StatusBadRequest, "User already exists", "")
        return
    }

    hashedPassword, err := ac.authService.HashPassword(req.Password)
    if err != nil {
        utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to hash password", err.Error())
        return
    }

    user := models.User{
        EmployeeID: req.EmployeeID,
        Email:      req.Email,
        Password:   hashedPassword,
        IsActive:   true,
    }

    if err := config.DB.Create(&user).Error; err != nil {
        utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to create user", err.Error())
        return
    }

    claims := models.JWTClaims{
        UserID:     user.ID,
        EmployeeID: employee.ID,
    }

    token, err := ac.authService.GenerateJWT(claims)
    if err != nil {
        utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to generate token", err.Error())
        return
    }

    userResponse := models.UserResponse{
        ID:          user.ID,
        EmployeeID:  user.EmployeeID,
        Email:       user.Email,
        IsActive:    user.IsActive,
        LastLoginAt: user.LastLoginAt,
        CreatedAt:   user.CreatedAt,
        UpdatedAt:   user.UpdatedAt,
    }

    employeeResponse := models.EmployeeResponse{
        ID:         employee.ID,
        Name:       employee.Name,
        DOB:        employee.DOB,
        CreatedAt:  employee.CreatedAt,
        UpdatedAt:  employee.UpdatedAt,
    }

    response := models.LoginResponse{
        Token:        token,
        RefreshToken: token, 
        User:         userResponse,
        Employee:     employeeResponse,
    }

    utils.SuccessResponse(c, http.StatusCreated, "User registered successfully", response)
}

// Login godoc
// @Summary Login user
// @Description Authenticate user and return JWT token
// @Tags authentication
// @Accept json
// @Produce json
// @Param credentials body models.LoginRequest true "Login credentials"
// @Success 200 {object} utils.APIResponse{data=models.LoginResponse}
// @Failure 400 {object} utils.APIResponse
// @Failure 401 {object} utils.APIResponse
// @Failure 500 {object} utils.APIResponse
// @Router /api/v1/auth/login [post]
func (ac *AuthController) Login(c *gin.Context) {
    var req models.LoginRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err.Error())
        return
    }

    var user models.User
    if err := config.DB.Preload("Employee").Where("email = ?", req.Email).First(&user).Error; err != nil {
        if err == gorm.ErrRecordNotFound {
            utils.ErrorResponse(c, http.StatusUnauthorized, "Invalid credentials", "")
            return
        }
        utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to find user", err.Error())
        return
    }

    if !user.IsActive {
        utils.ErrorResponse(c, http.StatusUnauthorized, "User account is disabled", "")
        return
    }

    if err := ac.authService.ComparePassword(user.Password, req.Password); err != nil {
        utils.ErrorResponse(c, http.StatusUnauthorized, "Invalid credentials", "")
        return
    }

    now := time.Now()
    user.LastLoginAt = &now
    config.DB.Save(&user)

    claims := models.JWTClaims{
        UserID:     user.ID,
        EmployeeID: user.Employee.ID,
    }

    token, err := ac.authService.GenerateJWT(claims)
    if err != nil {
        utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to generate token", err.Error())
        return
    }

    userResponse := models.UserResponse{
        ID:          user.ID,
        EmployeeID:  user.EmployeeID,
        Email:       user.Email,
        IsActive:    user.IsActive,
        LastLoginAt: user.LastLoginAt,
        CreatedAt:   user.CreatedAt,
        UpdatedAt:   user.UpdatedAt,
    }

    employeeResponse := models.EmployeeResponse{
        ID:         user.Employee.ID,
        Name:       user.Employee.Name,
        DOB:        user.Employee.DOB,
        CreatedAt:  user.Employee.CreatedAt,
        UpdatedAt:  user.Employee.UpdatedAt,
    }

    response := models.LoginResponse{
        Token:        token,
        RefreshToken: token, 
        User:         userResponse,
        Employee:     employeeResponse,
    }

    utils.SuccessResponse(c, http.StatusOK, "Login successful", response)
}

// GetProfile godoc
// @Summary Get user profile
// @Description Get current user profile information
// @Tags authentication
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} utils.APIResponse{data=models.LoginResponse}
// @Failure 401 {object} utils.APIResponse
// @Failure 500 {object} utils.APIResponse
// @Router /api/v1/auth/profile [get]
func (ac *AuthController) GetProfile(c *gin.Context) {
    employeeInfo, exists := c.Get("employee_info")
    if !exists {
        utils.ErrorResponse(c, http.StatusUnauthorized, "Employee information not found", "")
        return
    }

    employee, ok := employeeInfo.(*models.Employee)
    if !ok {
        utils.ErrorResponse(c, http.StatusInternalServerError, "Invalid employee information", "")
        return
    }

    var user models.User
    if err := config.DB.Where("employee_id = ?", employee.ID).First(&user).Error; err != nil {
        utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get user information", err.Error())
        return
    }

    userResponse := models.UserResponse{
        ID:          user.ID,
        EmployeeID:  user.EmployeeID,
        Email:       user.Email,
        IsActive:    user.IsActive,
        LastLoginAt: user.LastLoginAt,
        CreatedAt:   user.CreatedAt,
        UpdatedAt:   user.UpdatedAt,
    }

    employeeResponse := models.EmployeeResponse{
        ID:         employee.ID,
        Name:       employee.Name,
        DOB:        employee.DOB,
        CreatedAt:  employee.CreatedAt,
        UpdatedAt:  employee.UpdatedAt,
    }

    response := models.LoginResponse{
        Token:        "", 
        RefreshToken: "",
        User:         userResponse,
        Employee:     employeeResponse,
    }

    utils.SuccessResponse(c, http.StatusOK, "Profile retrieved successfully", response)
}

// Logout godoc
// @Summary Logout user
// @Description Logout current user (for future token invalidation)
// @Tags authentication
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} utils.APIResponse
// @Failure 401 {object} utils.APIResponse
// @Router /api/v1/auth/logout [post]
func (ac *AuthController) Logout(c *gin.Context) {
    utils.SuccessResponse(c, http.StatusOK, "Logout successful", nil)
}