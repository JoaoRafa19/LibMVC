package models

type UserRepository interface {
	CreateUser(user *User) error
	UpdateUser(id int64, user *User) (*User, error)
	GetUser(userId int64) (*User, error)
	GetAllUsers() ([]*User, error)
	DeleteUser(userId int64) error
}
