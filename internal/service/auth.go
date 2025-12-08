package service

import (
	"crypto/sha1"
	"errors"
	"fmt"
	"github.com/DeMarDeXis/VProj/internal/model"
	"github.com/DeMarDeXis/VProj/internal/storage"
	"github.com/golang-jwt/jwt"
	"os"
	"time"
)

const (
	envAuthSalt      = "AUTH_SALT"
	envJWTSigningKey = "JWT_SIGNING_KEY"
	userTokenTTL     = 24 * time.Hour
	adminTokenTTL    = 5 * 24 * time.Hour
)

type tokenClaims struct {
	jwt.StandardClaims
	UserId int    `json:"user_id"`
	Role   string `json:"role"`
}

type TokenInfo struct {
	UserID   int
	UserRole string
}

type AuthService struct {
	storage storage.Authorization
}

func NewAuthService(storage storage.Authorization) *AuthService {
	return &AuthService{
		storage: storage,
	}
}

func (s *AuthService) CreateUser(user model.User) (int, error) {
	user.Password = generatePasswordHash(user.Password)
	return s.storage.CreateUser(user)
}

func (s *AuthService) GenerateToken(username, password string) (string, error) {
	signingKey := os.Getenv(envJWTSigningKey)

	user, err := s.storage.GetUser(username, generatePasswordHash(password))
	if err != nil {
		return "", err
	}

	var ttl time.Duration
	switch user.Role {
	case "admin":
		ttl = adminTokenTTL
	default:
		ttl = userTokenTTL
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, &tokenClaims{
		jwt.StandardClaims{
			ExpiresAt: time.Now().Add(ttl).Unix(),
			IssuedAt:  time.Now().Unix(),
		},
		user.ID,
		user.Role,
	})

	return token.SignedString([]byte(signingKey))
}

// TODO: refactorimg this func if GenerateToken will be changed
func (s *AuthService) ParseToken(accessToken string) (*TokenInfo, error) {
	signingKey := os.Getenv(envJWTSigningKey)

	token, err := jwt.ParseWithClaims(accessToken, &tokenClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("invalid signing method")
		}

		return []byte(signingKey), nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*tokenClaims)
	if !ok {
		return nil, errors.New("token claims are not valid")
	}

	return &TokenInfo{UserID: claims.UserId, UserRole: claims.Role}, nil
}

func (s *AuthService) CreateRequestToAdminQueue(userID int, admin model.Admin) (int, error) {
	return s.storage.CreateRequestToAdminQueue(userID, admin)
}

func generatePasswordHash(password string) string {
	hash := sha1.New()
	hash.Write([]byte(password))
	salt := os.Getenv(envAuthSalt)

	return fmt.Sprintf("%x", hash.Sum([]byte(salt)))
}

func (s *AuthService) GetAllAdminRequests() ([]model.UserAdminData, error) {
	return s.storage.GetAllAdminRequests()
}
