package main

import (
	"github.com/jinzhu/gorm"
	_ "github.com/jinzhu/gorm/dialects/mysql"
	"github.com/marcoshuck/auth-go/pkg/config"
	"github.com/marcoshuck/auth-go/pkg/controller"
	"github.com/marcoshuck/auth-go/pkg/http"
	"github.com/marcoshuck/auth-go/pkg/logger"
	"github.com/marcoshuck/auth-go/pkg/model"
	"github.com/marcoshuck/auth-go/pkg/repository"
	"github.com/marcoshuck/auth-go/pkg/service"
	"github.com/marcoshuck/auth-go/pkg/validator"
	"go.uber.org/zap"
)

func main() {
	// Initialize logger
	logger.Init()
	defer logger.Sync()
	log := logger.Get()

	log.Info("Starting auth service")

	// Load configuration
	cfg, err := config.GetConfig()
	if err != nil {
		log.Fatal("Failed to load configuration", zap.Error(err))
	}
	log.Info("Configuration loaded")

	// Initialize router
	router := http.NewRouter()
	log.Info("Router initialized")

	// Initialize db connection
	db, err := gorm.Open("mysql", cfg.GetDSN())
	if err != nil {
		log.Fatal("Failed to connect to database", zap.Error(err))
	}
	log.Info("Database connection established")

	// Set connection pool settings
	db.DB().SetMaxIdleConns(10)
	db.DB().SetMaxOpenConns(100)
	db.LogMode(cfg.IsDevelopment())

	// Migrate models
	model.Migrate(db)
	log.Info("Database migrations completed")

	// Initialize validator
	v := validator.NewValidator()
	log.Info("Validator initialized")

	// Initialize user layers
	userRepository := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepository, v)
	log.Info("User service initialized")

	// Initialize auth layers
	authService := service.NewAuthService(userService, v, []byte(cfg.JWT.SecretKey))
	authController := controller.NewAuthController(authService)
	log.Info("Auth service initialized")

	// Register routes
	router = http.Register(router, authController, authService)
	log.Info("Routes registered")

	// Run http server
	serverAddr := cfg.GetServerAddress()
	log.Info("Starting HTTP server", zap.String("address", serverAddr))
	err = router.Run(serverAddr)
	if err != nil {
		log.Fatal("Failed to start HTTP server", zap.Error(err))
	}
}
