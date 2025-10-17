package service

import (
	"github.com/google/uuid"
	"github.com/marcoshuck/auth-go/pkg/dto"
	"github.com/marcoshuck/auth-go/pkg/logger"
	"github.com/marcoshuck/auth-go/pkg/model"
	"github.com/marcoshuck/auth-go/pkg/repository"
	"github.com/marcoshuck/auth-go/pkg/validator"
	"go.uber.org/zap"
)

// UserService is the service used to get and create users.
type UserService interface {
	// Get gets an user with the given UUID.
	Get(uuid string) (*model.User, error)

	// GetByEmail gets an user with the given email.
	GetByEmail(email string) (*model.User, error)

	// Create creates a new user from the given create user dto.
	Create(createUser dto.CreateUser) (*model.User, error)
}

// userService is a UserService implementation.
type userService struct {
	repository repository.UserRepository
	validator  validator.Validator
}

// Get gets an user with the given UUID.
func (u userService) Get(uuid string) (*model.User, error) {
	log := logger.Get()
	
	user, err := u.repository.Get(uuid)
	if err != nil {
		log.Error("Failed to get user by UUID", zap.String("uuid", uuid), zap.Error(err))
		return nil, err
	}
	
	log.Debug("User retrieved successfully", zap.String("uuid", uuid))
	return user, nil
}

// GetByEmail gets an user with the given email.
func (u userService) GetByEmail(email string) (*model.User, error) {
	log := logger.Get()
	
	user, err := u.repository.GetByEmail(email)
	if err != nil {
		log.Error("Failed to get user by email", zap.String("email", email), zap.Error(err))
		return nil, err
	}
	
	log.Debug("User retrieved successfully by email", zap.String("email", email))
	return user, nil
}

// Create creates a new user from the given create user dto.
func (u userService) Create(createUser dto.CreateUser) (*model.User, error) {
	log := logger.Get()
	
	userUUID := uuid.New().String()
	user, err := u.repository.Create(model.User{
		UUID:      userUUID,
		FirstName: createUser.FirstName,
		LastName:  createUser.LastName,
		Email:     createUser.Email,
		Username:  createUser.Username,
		Password:  createUser.Password,
	})
	if err != nil {
		log.Error("Failed to create user", 
			zap.String("uuid", userUUID),
			zap.String("email", createUser.Email),
			zap.Error(err))
		return nil, err
	}
	
	log.Info("User created successfully", 
		zap.String("uuid", userUUID),
		zap.String("email", user.Email))
	return user, nil
}

// NewUserService initializes a new UserService implementation with the given user repository.
func NewUserService(repository repository.UserRepository, validator validator.Validator) UserService {
	return &userService{
		repository: repository,
		validator:  validator,
	}
}
