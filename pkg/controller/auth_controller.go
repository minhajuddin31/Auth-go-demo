package controller

import (
	"github.com/gin-gonic/gin"
	"github.com/marcoshuck/auth-go/pkg/dto"
	"github.com/marcoshuck/auth-go/pkg/logger"
	"github.com/marcoshuck/auth-go/pkg/model"
	"github.com/marcoshuck/auth-go/pkg/service"
	"go.uber.org/zap"
	"net/http"
)

// AuthController groups a set of methods to login and register into the system.
type AuthController interface {
	// Login is the handler for the login route.
	Login(ctx *gin.Context)
	// Register is the handler for the register route.
	Register(ctx *gin.Context)
	// KeepAlive validates the access token and returns user information if valid.
	KeepAlive(ctx *gin.Context)
	// Logout invalidates the access token.
	Logout(ctx *gin.Context)
}

// authController is an AuthController implementation.
type authController struct {
	// authService is the service used by the auth controller handlers.
	authService service.AuthService
}

// Login is the handler that checks if the given email and password match an active user.
// If the user exists, and the password is correct, it returns an access token.
func (a authController) Login(ctx *gin.Context) {
	log := logger.Get()
	
	var body dto.Login
	err := ctx.BindJSON(&body)
	if err != nil {
		log.Error("Failed to bind login request body", zap.Error(err))
		ctx.AbortWithStatusJSON(http.StatusBadRequest, err)
		return
	}

	log.Info("Login attempt", zap.String("email", body.Email))
	token, expiresAt, err := a.authService.Login(body)
	if err != nil {
		log.Error("Login failed", zap.String("email", body.Email), zap.Error(err))
		ctx.AbortWithStatusJSON(http.StatusForbidden, err)
		return
	}

	log.Info("Login successful", zap.String("email", body.Email))
	ctx.JSON(http.StatusOK, gin.H{
		"access_token": token,
		"expires_at":   expiresAt,
	})
}

// Register is the handler that creates a new user.
func (a authController) Register(ctx *gin.Context) {
	log := logger.Get()
	
	var body dto.Register
	err := ctx.BindJSON(&body)
	if err != nil {
		log.Error("Failed to bind register request body", zap.Error(err))
		ctx.AbortWithStatusJSON(http.StatusBadRequest, err)
		return
	}

	log.Info("Registration attempt", 
		zap.String("email", body.Email),
		zap.String("username", body.Username))
	
	user, err := a.authService.Register(body)
	if err != nil {
		log.Error("Registration failed", 
			zap.String("email", body.Email),
			zap.String("username", body.Username),
			zap.Error(err))
		ctx.AbortWithStatusJSON(http.StatusBadRequest, err)
		return
	}

	log.Info("Registration successful", 
		zap.String("email", user.Email),
		zap.String("username", user.Username))
	ctx.JSON(http.StatusOK, user.ToPublic())
}

// KeepAlive validates the access token and returns user information if valid.
func (a authController) KeepAlive(ctx *gin.Context) {
	log := logger.Get()
	
	// Get user from context (set by middleware)
	userInterface, exists := ctx.Get("user")
	if !exists {
		log.Error("User not found in context")
		ctx.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "user not found in context"})
		return
	}
	
	user := userInterface.(*model.User)
	
	log.Info("Keep-alive successful", zap.String("email", user.Email))
	ctx.JSON(http.StatusOK, gin.H{
		"valid": true,
		"user":  user.ToPublic(),
	})
}

// Logout invalidates the access token.
func (a authController) Logout(ctx *gin.Context) {
	log := logger.Get()
	
	// Get user from context (set by middleware)
	userInterface, exists := ctx.Get("user")
	if !exists {
		log.Error("User not found in context")
		ctx.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "user not found in context"})
		return
	}
	
	user := userInterface.(*model.User)
	
	// Get token from context (set by middleware)
	token, exists := ctx.Get("token")
	if !exists {
		log.Error("Token not found in context")
		ctx.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "token not found in context"})
		return
	}
	
	tokenStr := token.(string)
	
	log.Info("Logout request", zap.String("email", user.Email))
	
	// Logout the user (invalidate token)
	err := a.authService.Logout(tokenStr)
	if err != nil {
		log.Error("Logout failed", zap.String("email", user.Email), zap.Error(err))
		ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "failed to logout"})
		return
	}
	
	log.Info("Logout successful", zap.String("email", user.Email))
	ctx.JSON(http.StatusOK, gin.H{
		"message": "Successfully logged out",
		"user":    user.ToPublic(),
	})
}

// NewAuthController initializes a new AuthController implementation with the given service.AuthService.
func NewAuthController(authService service.AuthService) AuthController {
	return &authController{
		authService: authService,
	}
}
