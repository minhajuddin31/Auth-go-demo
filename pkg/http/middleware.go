package http

import (
	"github.com/gin-gonic/gin"
	"github.com/marcoshuck/auth-go/pkg/logger"
	"github.com/marcoshuck/auth-go/pkg/service"
	"go.uber.org/zap"
	"net/http"
)

// ExtractToken extracts the Bearer token from the Authorization header
func ExtractToken() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		log := logger.Get()
		
		// Extract token from Authorization header
		authHeader := ctx.GetHeader("Authorization")
		if authHeader == "" {
			log.Error("Missing Authorization header")
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing authorization header"})
			return
		}
		
		// Check if the header starts with "Bearer "
		if len(authHeader) < 7 || authHeader[:7] != "Bearer " {
			log.Error("Invalid Authorization header format")
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid authorization header format"})
			return
		}
		
		// Extract the token (remove "Bearer " prefix)
		token := authHeader[7:]
		
		// Store the token in the context for later use
		ctx.Set("token", token)
		ctx.Next()
	}
}

// ValidateToken validates the token and stores user information in context
func ValidateToken(authService service.AuthService) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		log := logger.Get()
		
		// Get token from context (set by ExtractToken middleware)
		token, exists := ctx.Get("token")
		if !exists {
			log.Error("Token not found in context")
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token not found"})
			return
		}
		
		tokenStr := token.(string)
		log.Info("Validating token", zap.String("token", tokenStr[:10]+"..."))
		
		// Validate the token
		user, err := authService.ValidateToken(tokenStr)
		if err != nil {
			log.Error("Token validation failed", zap.Error(err))
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			return
		}
		
		// Store user information in context
		ctx.Set("user", user)
		log.Info("Token validated successfully", zap.String("email", user.Email))
		ctx.Next()
	}
} 