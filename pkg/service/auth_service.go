package service

import (
	"errors"
	"github.com/marcoshuck/auth-go/pkg/dto"
	"github.com/marcoshuck/auth-go/pkg/jwt"
	"github.com/marcoshuck/auth-go/pkg/logger"
	"github.com/marcoshuck/auth-go/pkg/model"
	"github.com/marcoshuck/auth-go/pkg/password"
	"github.com/marcoshuck/auth-go/pkg/validator"
	"go.uber.org/zap"
)

// AuthService groups a set of methods to login and register an user into the system.
type AuthService interface {
	// Login checks if the given login credentials are valid and returns a token and the expiration time.
	Login(input dto.Login) (string, int64, error)
	// Register checks if the given sign up credentials are valid and returns the user that was created.
	Register(input dto.Register) (*model.User, error)
	// ValidateToken validates the given access token and returns user information if valid.
	ValidateToken(token string) (*model.User, error)
	// Logout invalidates the given access token
	Logout(token string) error
}

// authService is a AuthService implementation.
type authService struct {
	// userService is the reference to a UserService used to get and create users.
	userService UserService
	// secretKey is the key used to sign tokens.
	secretKey []byte
	validator validator.Validator
	// blacklist manages invalidated tokens
	blacklist TokenBlacklist
}

// Login checks if the given login credentials are valid and returns a token and the expiration time.
func (a *authService) Login(input dto.Login) (string, int64, error) {
	log := logger.Get()

	// Validate input
	err := a.validator.Struct(input)
	if err != nil {
		log.Error("Login validation failed", zap.Error(err))
		return "", 0, err
	}

	// Get the user by email.
	user, err := a.userService.GetByEmail(input.Email)
	if err != nil {
		log.Error("Failed to get user by email", zap.String("email", input.Email), zap.Error(err))
		return "", 0, err
	}

	// Compare passwords
	ok := password.Compare(input.Password, user.Password)
	if !ok {
		log.Warn("Invalid login attempt", zap.String("email", input.Email))
		return "", 0, errors.New("invalid credentials")
	}

	// Sign the token
	token, expiresAt, err := jwt.Encode(jwt.JWT{
		UUID:      user.UUID,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Email:     user.Email,
	}, a.secretKey)

	if err != nil {
		log.Error("Failed to generate JWT token", zap.Error(err))
		return "", 0, err
	}

	log.Info("User logged in successfully", zap.String("email", user.Email))
	return *token, *expiresAt, nil
}

// Register checks if the given sign up credentials are valid and returns the user that was created.
func (a *authService) Register(input dto.Register) (*model.User, error) {
	log := logger.Get()

	// Validate input
	err := a.validator.Struct(input)
	if err != nil {
		log.Error("Registration validation failed", zap.Error(err))
		return nil, err
	}

	// Generate password
	pass, err := password.Generate(input.Password)
	if err != nil {
		log.Error("Failed to generate password hash", zap.Error(err))
		return nil, err
	}

	// Create user dto
	user := dto.CreateUser{
		FirstName: input.FirstName,
		LastName:  input.LastName,
		Email:     input.Email,
		Username:  input.Username,
		Password:  *pass,
	}

	// Delegate user creation to user service.
	result, err := a.userService.Create(user)
	if err != nil {
		log.Error("Failed to create user", zap.String("email", input.Email), zap.Error(err))
		return nil, err
	}

	log.Info("User registered successfully", zap.String("email", result.Email))
	return result, nil
}

// ValidateToken validates the given access token and returns user information if valid.
func (a *authService) ValidateToken(token string) (*model.User, error) {
	log := logger.Get()

	// Check if token is blacklisted
	if a.blacklist.IsBlacklisted(token) {
		log.Warn("Token is blacklisted", zap.String("token", token[:10]+"..."))
		return nil, errors.New("token has been invalidated")
	}

	// Decode the JWT token
	jwtData, err := jwt.Decode(token, a.secretKey)
	if err != nil {
		log.Error("Failed to decode JWT token", zap.Error(err))
		return nil, errors.New("invalid token")
	}

	// Get the user by UUID to ensure the user still exists and is active
	user, err := a.userService.Get(jwtData.UUID)
	if err != nil {
		log.Error("Failed to get user by UUID", zap.String("uuid", jwtData.UUID), zap.Error(err))
		return nil, errors.New("user not found")
	}

	log.Info("Token validated successfully", zap.String("email", user.Email))
	return user, nil
}

// Logout invalidates the given access token
func (a *authService) Logout(token string) error {
	log := logger.Get()

	// Decode the JWT token to get expiration time
	jwtData, err := jwt.Decode(token, a.secretKey)
	if err != nil {
		log.Error("Failed to decode JWT token for logout", zap.Error(err))
		return errors.New("invalid token")
	}

	// Get token expiration from claims
	claims, err := jwt.GetClaims(token, a.secretKey)
	if err != nil {
		log.Error("Failed to get token claims for logout", zap.Error(err))
		return errors.New("invalid token")
	}

	// Add token to blacklist
	err = a.blacklist.AddToken(token, claims.ExpiresAt)
	if err != nil {
		log.Error("Failed to add token to blacklist", zap.Error(err))
		return errors.New("failed to logout")
	}

	log.Info("User logged out successfully", zap.String("email", jwtData.Email))
	return nil
}

// NewAuthService initializes a new authentication service using an UserService and a secretKey.
func NewAuthService(userService UserService, validator validator.Validator, secretKey []byte) AuthService {
	return &authService{
		userService: userService,
		validator:   validator,
		secretKey:   secretKey,
		blacklist:   NewTokenBlacklist(),
	}
}
