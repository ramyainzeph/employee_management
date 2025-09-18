package middleware

// import (
//     "employee-management/models"
//     "employee-management/pkg"
//     "fmt"
//     "net/http"
//     "strings"

//     "github.com/gin-gonic/gin"
//     "github.com/golang-jwt/jwt/v5"
// )

// // JWTAuthMiddleware middleware for jwt authentication
// type JWTAuthMiddleware struct {
//     logger          pkg.Logger
//     auth            pkg.AuthService
//     employeeInfoSvc pkg.EmployeeInfoService
// }

// // NewJWTAuthMiddleware creates new jwt auth middleware
// func NewJWTAuthMiddleware(
//     logger pkg.Logger,
//     auth pkg.AuthService,
//     employeeInfoSvc pkg.EmployeeInfoService,
// ) JWTAuthMiddleware {
//     return JWTAuthMiddleware{
//         logger:          logger,
//         auth:            auth,
//         employeeInfoSvc: employeeInfoSvc,
//     }
// }

// // GetEmployeeInfoFromContext retrieves employee info from context
// func GetEmployeeInfoFromContext(ctx *gin.Context, employeeService pkg.EmployeeInfoService) (*models.Employee, error) {
//     claims, exists := ctx.Get("claims")
//     if !exists {
//         return nil, fmt.Errorf("claims not found in context")
//     }

//     fmt.Printf("Claims: %+v\n", claims)
//     fmt.Printf("Type of claims: %T\n", claims)

//     claimsMap, ok := claims.(jwt.MapClaims)
//     if !ok {
//         return nil, fmt.Errorf("invalid claims format: expected jwt.MapClaims, got %T", claims)
//     }

//     email, ok := claimsMap["email"].(string)
//     if !ok || email == "" {
//         return nil, fmt.Errorf("email claim missing or invalid")
//     }

//     return employeeService.GetEmployeeInfoFromContext(ctx, claimsMap)
// }

// // Setup sets up jwt auth middleware
// func (m JWTAuthMiddleware) Setup() {}

// // Handler returns the JWT authentication handler
// func (m JWTAuthMiddleware) Handler() gin.HandlerFunc {
//     return func(ctx *gin.Context) {
//         authHeader := ctx.Request.Header.Get("Authorization")
//         if authHeader == "" {
//             m.logger.Error("Authorization header is missing")
//             ctx.JSON(http.StatusUnauthorized, gin.H{
//                 "error": "Not Authorized",
//             })
//             ctx.Abort()
//             return
//         }

//         parts := strings.Split(authHeader, " ")
//         if len(parts) != 2 || parts[0] != "Bearer" {
//             m.logger.Error("Invalid Authorization header format")
//             ctx.JSON(http.StatusUnauthorized, gin.H{
//                 "error": "Not Authorized",
//             })
//             ctx.Abort()
//             return
//         }

//         tokenStr := parts[1]

//         isValid, claims, err := m.auth.VerifyJWT(tokenStr)

//         if err != nil {
//             m.logger.Error("Token verification error: %v", err)
//             ctx.JSON(http.StatusUnauthorized, gin.H{
//                 "error": err.Error(),
//             })
//             ctx.Abort()
//             return
//         }

//         if !isValid {
//             m.logger.Error("Invalid token")
//             ctx.JSON(http.StatusUnauthorized, gin.H{
//                 "error": "Invalid token",
//             })
//             ctx.Abort()
//             return
//         }

//         ctx.Set("claims", claims)

//         employeeInfo, err := GetEmployeeInfoFromContext(ctx, m.employeeInfoSvc)
//         if err != nil {
//             m.logger.Error("Failed to get employee info: %v", err)
//             ctx.JSON(http.StatusUnauthorized, gin.H{
//                 "error": "Employee information not found: " + err.Error(),
//             })
//             ctx.Abort()
//             return
//         }

//         ctx.Set("employee_info", employeeInfo)
//         ctx.Set("employee_id", employeeInfo.ID)
//         ctx.Set("belongs_to_id", employeeInfo.ID)
//         ctx.Next()
//     }
// }

// // OptionalJWTMiddleware for optional authentication (doesn't abort on missing token)
// func (m JWTAuthMiddleware) OptionalHandler() gin.HandlerFunc {
//     return func(ctx *gin.Context) {
//         authHeader := ctx.Request.Header.Get("Authorization")
//         if authHeader == "" {
//             ctx.Next()
//             return
//         }

//         parts := strings.Split(authHeader, " ")
//         if len(parts) != 2 || parts[0] != "Bearer" {
//             ctx.Next()
//             return
//         }

//         tokenStr := parts[1]
//         isValid, claims, err := m.auth.VerifyJWT(tokenStr)

//         if err != nil || !isValid {
//             ctx.Next()
//             return
//         }

//         ctx.Set("claims", claims)
        
//         employeeInfo, err := GetEmployeeInfoFromContext(ctx, m.employeeInfoSvc)
//         if err == nil {
//             ctx.Set("employee_info", employeeInfo)
//             ctx.Set("employee_id", employeeInfo.ID)
//             ctx.Set("belongs_to_id", employeeInfo.ID)
//         }

//         ctx.Next()
//     }
// }