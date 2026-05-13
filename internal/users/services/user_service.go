package services

import (
	"libmvc/internal/users/models"
	"time"
)

type UserService struct {
	userRepo models.UserRepository
}

// CreateUser implements [models.UserService].
func (u *UserService) CreateUser(user *models.User) error {
	// validate
	
	user.CreatedAt = time.Now()
	user.UpdateAt = time.Now() 

	return u.userRepo.CreateUser(user)
}

// DeleteUser implements [models.UserService].
func (u *UserService) DeleteUser(userId int64) error {
	return u.userRepo.DeleteUser(userId)
}

// GetAllUsers implements [models.UserService].
func (u *UserService) GetAllUsers() ([]*models.User, error) {
	return u.userRepo.GetAllUsers()
}

// GetUser implements [models.UserService].
func (u *UserService) GetUser(userId int64) (*models.User, error) {
	return u.userRepo.GetUser(userId)
}

// UpdateUser implements [models.UserService].
func (u *UserService) UpdateUser(id int64, user *models.User) (*models.User, error) {
	user.UpdateAt = time.Now()
	return u.userRepo.UpdateUser(id, user)
}

func NewUserService(userRepo models.UserRepository) models.UserService {
	return &UserService{
		userRepo: userRepo,
	}
}
