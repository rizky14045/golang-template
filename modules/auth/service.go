package auth

import (
	"errors"
	"template/modules/user"

	"github.com/gin-gonic/gin"
)

type AuthService interface {
	FindByEmail(email string) (*user.User, error)
	JwtToken(user *user.User) (string, error)
}
type authService struct {
	repo AuthRepository
}

func NewAuthService(repo AuthRepository) AuthService {
	return &authService{repo: repo}
}
func (s *authService) FindByEmail(email string) (*user.User, error) {
	user, err := s.repo.FindByEmail(email)
	if err != nil {
		return nil, err
	}
	return user, nil
}
func (s *authService) JwtToken(user *user.User) (string, error) {
	token, err := s.repo.JwtToken(user)
	if err != nil {
		return "", err
	}
	return token, nil
}

func (s *authService) GetCurrentUser(context *gin.Context) (*user.User, error) {
	email, exists := context.Get("email")
	if !exists {
		return nil, errors.New("user not found in context")
	}
	user, err := s.repo.FindByEmail(email.(string))
	if err != nil {
		return nil, err
	}
	return user, nil
}
