package repositories

import (
	"errors"
	"libmvc/internal/users/models"
	"sync"
	"time"
)

type UserRepository struct {
	users  map[int64]*models.User
	mu     sync.Mutex
	nextID int64
}

// CreateUser implements [models.UserRepository].
func (u *UserRepository) CreateUser(user *models.User) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	user.ID = u.nextID
	u.nextID++
	u.users[user.ID] = user

	return nil
}

// DeleteUser implements [models.UserRepository].
func (u *UserRepository) DeleteUser(userId int64) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	_, ok := u.users[userId]

	if !ok {
		return errors.New("user not found")
	}

	delete(u.users, userId)

	return nil

}

// GetAllUsers implements [models.UserRepository].
func (u *UserRepository) GetAllUsers() ([]*models.User, error) {
	u.mu.Lock()
	defer u.mu.Unlock()

	users := make([]*models.User, 0, len(u.users))

	for _, user := range u.users {
		users = append(users, user)
	}

	return users, nil
}

// GetUser implements [models.UserRepository].
func (u *UserRepository) GetUser(userId int64) (*models.User, error) {
	u.mu.Lock()
	defer u.mu.Unlock()

	user, ok := u.users[userId]

	if !ok {
		return nil, errors.New("user not found")
	}

	return user, nil
}

// UpdateUser implements [models.UserRepository].
func (u *UserRepository) UpdateUser(id int64, newUser *models.User) (*models.User, error) {
	u.mu.Lock()
	defer u.mu.Unlock()

	user, ok := u.users[id]

	if !ok {
		return nil, errors.New("user not found")
	}
	newUser.ID = id
	newUser.CreatedAt = user.CreatedAt
	newUser.UpdateAt = time.Now()
	u.users[id] = newUser

	return newUser, nil

}

func NewUserRepository() models.UserRepository {
	return &UserRepository{
		users:  make(map[int64]*models.User),
		nextID: 1,
	}
}
