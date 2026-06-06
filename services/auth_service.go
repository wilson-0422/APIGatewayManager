package services

import (
	"database/sql"
	"errors"

	"github.com/apigateway-manager/database"
	"github.com/apigateway-manager/models"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct{}

func NewAuthService() *AuthService {
	return &AuthService{}
}

func (s *AuthService) Authenticate(username, password string) (*models.User, error) {
	user := &models.User{}
	var isActive int
	err := database.DB.QueryRow(
		"SELECT id, username, password_hash, email, role, is_active, created_at, updated_at FROM users WHERE username = ?",
		username,
	).Scan(&user.ID, &user.Username, &user.PasswordHash, &user.Email, &user.Role, &isActive, &user.CreatedAt, &user.UpdatedAt)

	if err == sql.ErrNoRows {
		return nil, errors.New("用户名或密码错误")
	}
	if err != nil {
		return nil, err
	}

	user.IsActive = isActive == 1
	if !user.IsActive {
		return nil, errors.New("用户已被禁用")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, errors.New("用户名或密码错误")
	}

	return user, nil
}

func (s *AuthService) GetUserByID(id int64) (*models.User, error) {
	user := &models.User{}
	var isActive int
	err := database.DB.QueryRow(
		"SELECT id, username, password_hash, email, role, is_active, created_at, updated_at FROM users WHERE id = ?",
		id,
	).Scan(&user.ID, &user.Username, &user.PasswordHash, &user.Email, &user.Role, &isActive, &user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		return nil, err
	}
	user.IsActive = isActive == 1
	return user, nil
}

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}