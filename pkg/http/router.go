package http

import (
	"github.com/gin-gonic/gin"
	"github.com/marcoshuck/auth-go/pkg/controller"
	"github.com/marcoshuck/auth-go/pkg/service"
)

// NewRouter initializes a new gin router.
func NewRouter() *gin.Engine {
	return gin.Default()
}

func Register(router *gin.Engine, auth controller.AuthController, authService service.AuthService) *gin.Engine {
	// Public routes
	group := router.Group("/auth")
	{
		group.POST("/login", auth.Login)
		group.POST("/register", auth.Register)
	}
	
	// Protected routes (require authentication)
	protected := router.Group("/auth")
	protected.Use(ExtractToken(), ValidateToken(authService))
	{
		protected.GET("/keep-alive", auth.KeepAlive)
		protected.POST("/logout", auth.Logout)
	}

	
	
	return router
}
