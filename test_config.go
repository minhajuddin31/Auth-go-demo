package main

import (
	"fmt"
	"log"

	"github.com/marcoshuck/auth-go/pkg/config"
	"github.com/spf13/viper"
)

func main() {
	cfg, err := config.GetConfig()
	if err != nil {
		log.Fatal("Failed to load configuration:", err)
	}

	fmt.Println("Configuration loaded successfully!")
	fmt.Printf("Database Host: %s\n", cfg.Database.Host)
	fmt.Printf("Database Port: %d\n", cfg.Database.Port)
	fmt.Printf("Server Port: %s\n", cfg.Server.Port)
	fmt.Printf("JWT Secret Key: %s\n", cfg.JWT.SecretKey)
	fmt.Printf("Environment: %s\n", viper.GetString("environment"))
} 