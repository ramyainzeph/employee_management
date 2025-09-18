package main

import (
    "log"
    "employee-management/config"
    "employee-management/middleware"
    "employee-management/models"
    "employee-management/routes"
    _ "employee-management/docs"

    "github.com/gin-gonic/gin"
)

// @title Employee Management API with JWT Authentication
// @version 1.0
// @description This is a complete employee management system API with hierarchical reporting structure and JWT authentication
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8080
// @BasePath /
// @schemes http https

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.

func main() {
    config.ConnectDB()

    err := config.DB.AutoMigrate(
        &models.Employee{},
        &models.EmployeeDetails{},
        &models.User{},
    )
    if err != nil {
        log.Fatal("Failed to migrate database:", err)
    }

    r := gin.Default()

    r.Use(middleware.CORSMiddleware())

    routes.SetupRoutes(r)

    log.Println("Server starting on port 8080...")
    log.Println("Swagger documentation available at: http://localhost:8080/swagger/index.html")
    if err := r.Run(":8080"); err != nil {
        log.Fatal("Failed to start server:", err)
    }
}