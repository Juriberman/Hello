package services

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/mairuu/sa-backend/internal/models"
	"github.com/mairuu/sa-backend/internal/repositories"
	"github.com/mairuu/sa-backend/pkg/utils"
)

type AuthService struct {
	userRepo    *repositories.UserRepository
	UserService *UserService
}

func NewAuthService(userRepo *repositories.UserRepository) *AuthService {
	return &AuthService{
		userRepo: userRepo,
	}
}

type LoginParam struct {
	Email    string
	Password string
}

func (s *AuthService) Login(param LoginParam) (string, *models.User, error) {
	user, err := s.userRepo.GetByEmail(param.Email)
	if err != nil {
		return "", nil, fmt.Errorf("invalid credentials")
	}

	if !utils.CheckPassword(user.PasswordHash, param.Password) {
		return "", nil, fmt.Errorf("invalid credentials")
	}

	token, err := s.generateToken(user.ID)
	if err != nil {
		return "", nil, fmt.Errorf("failed to generate token: %w", err)
	}

	return token, user, nil
}

func (s *AuthService) ValidateToken(tokenString string) (uint, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		// Todo:
		return []byte("secret"), nil
	})

	if err != nil {
		return 0, fmt.Errorf("invalid token: %w", err)
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		userID := uint(claims["user_id"].(float64))
		if exists, _ := s.userRepo.Exists(userID); exists {
			return userID, nil
		}
	}

	return 0, fmt.Errorf("invalid token")
}

func (s *AuthService) generateToken(userID uint) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		// Todo:
		"exp": time.Now().Add(time.Hour * time.Duration(24)).Unix(),
		"iat": time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	// Todo:
	return token.SignedString([]byte("secret"))
}
