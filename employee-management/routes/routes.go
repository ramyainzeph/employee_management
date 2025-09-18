package routes

import (
    "employee-management/controllers"
    // "employee-management/middleware"
    "employee-management/pkg"
    "employee-management/services"
    
    "github.com/gin-gonic/gin"
    swaggerFiles "github.com/swaggo/files"
    ginSwagger "github.com/swaggo/gin-swagger"
)

func SetupRoutes(r *gin.Engine) {
    logger := pkg.NewLogger()
    authService := services.NewAuthService(logger)

    employeeController := &controllers.EmployeeController{}
    employeeDetailsController := &controllers.EmployeeDetailsController{}
    authController := controllers.NewAuthController(logger, authService)

    public := r.Group("/api/v1")
    {
        auth := public.Group("/auth")
        {
            auth.POST("/register", authController.Register)
            auth.POST("/login", authController.Login)
        }

        public.GET("/employees", employeeController.GetAllEmployees)
        public.GET("/employees/:id", employeeController.GetEmployeeByID)
    }

    protected := r.Group("/api/v1")
    {
        auth := protected.Group("/auth")
        {
            auth.GET("/profile", authController.GetProfile)
            auth.POST("/logout", authController.Logout)
        }

        employees := protected.Group("/employees")
        {
            employees.POST("", employeeController.CreateEmployee)
            employees.PUT("/:id", employeeController.UpdateEmployee)
            employees.DELETE("/:id", employeeController.DeleteEmployee)
        }

        employeeDetails := protected.Group("/employee-details")
        {
            employeeDetails.POST("", employeeDetailsController.CreateEmployeeDetails)
            employeeDetails.GET("/hierarchy", employeeDetailsController.GetEmployeeHierarchy)
            employeeDetails.GET("/subordinates/:id", employeeDetailsController.GetEmployeeSubordinates)
            employeeDetails.PUT("/:id", employeeDetailsController.UpdateEmployeeDetails)
        }
    }

    r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
    
    r.GET("/health", func(c *gin.Context) {
        c.JSON(200, gin.H{
            "status":  "OK",
            "message": "Employee Management API is running",
        })
    })
}