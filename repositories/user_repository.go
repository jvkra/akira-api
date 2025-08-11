package repositories

import (
	"github.com/jvkra/akira-api/models"
	"gorm.io/gorm"
)

type userRepository struct {
	DB *gorm.DB
}

type UserRepository interface {
	CreateUser(*models.User) error
	DeleteUser(*models.User) error
	UpdateUser(*models.User) error

	GetUserCount() (int64, error)
	GetAllEmails() ([]string, error)
	GetAllUsernames() ([]string, error)
	GetAllUsers() ([]models.User, error)

	GetUserByID(uint) (*models.User, error)
	GetUserByEmail(string) (*models.User, error)
	GetUserByUsername(string) (*models.User, error)

	GetUserOrders(uint) ([]models.Order, error)
	GetUserAddresses(uint) ([]models.Address, error)

	GetPasswordByID(uint) (*string, error)
	GetPasswordByEmail(string) (*string, error)
	GetPasswordByUsername(string) (*string, error)
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{
		DB: db,
	}
}

func (u *userRepository) CreateUser(user *models.User) error {
	return u.DB.Create(user).Error
}

func (u *userRepository) DeleteUser(user *models.User) error {
	return u.DB.Delete(user).Error
}

func (u *userRepository) UpdateUser(user *models.User) error {
	return u.DB.Updates(user).Error
}

func (u *userRepository) GetUserByID(userID uint) (*models.User, error) {
	var user models.User

	if err := u.DB.First(&user, userID).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

func (u *userRepository) GetUserByEmail(email string) (*models.User, error) {
	var user models.User

	if err := u.DB.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

func (u *userRepository) GetUserByUsername(
	username string,
) (*models.User, error) {
	var user models.User
	err := u.DB.Where("username = ?", username).First(&user).Error

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (u *userRepository) GetAllUsers() ([]models.User, error) {
	var users []models.User

	if err := u.DB.Find(&users).Error; err != nil {
		return nil, err
	}

	return users, nil
}

func (u *userRepository) GetAllEmails() ([]string, error) {
	var emails []string

	if err := u.DB.Pluck("Email", &emails).Error; err != nil {
		return nil, err
	}

	return emails, nil
}

func (u *userRepository) GetAllUsernames() ([]string, error) {
	var usernames []string

	if err := u.DB.Pluck("Username", &usernames).Error; err != nil {
		return nil, err
	}

	return usernames, nil
}

func (u *userRepository) GetUserCount() (int64, error) {
	var userCount int64

	if err := u.DB.Model(&models.User{}).Count(&userCount).Error; err != nil {
		return 0, err
	}

	return userCount, nil
}

func (u *userRepository) GetPasswordByID(userID uint) (*string, error) {
	var user struct {
		Password string `gorm:"column:Password"`
	}

	err := u.DB.Select("Password").First(&user, userID).Error

	if err != nil {
		return nil, err
	}

	return &user.Password, nil
}

func (u *userRepository) GetPasswordByEmail(
	email string,
) (*string, error) {
	var user struct {
		Password string `gorm:"column:Password"`
	}

	err := u.DB.Select("Password").Where("email = ?", email).First(&user).Error

	if err != nil {
		return nil, err
	}

	return &user.Password, nil
}

func (u *userRepository) GetPasswordByUsername(
	username string,
) (*string, error) {
	var user struct {
		Password string `gorm:"column:Password"`
	}

	err := u.DB.Select("Password").Where("username = ?").First(&user).Error

	if err != nil {
		return nil, err
	}

	return &user.Password, nil
}

func (u *userRepository) GetUserOrders(userID uint) ([]models.Order, error) {
	var orders []models.Order
	err := u.DB.Where("user_id = ?", userID).Find(&orders).Error

	if err != nil {
		return nil, err
	}

	return orders, nil
}

func (u *userRepository) GetUserAddresses(userID uint) ([]models.Address, error) {
	var addresses []models.Address
	err := u.DB.Where("user_id = ?", userID).Find(&addresses).Error

	if err != nil {
		return nil, err
	}

	return addresses, nil
}
