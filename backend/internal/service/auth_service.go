package service

import (
	"context"
	"strings"
	"time"

	"github.com/archi0001/CTF_Platform_New_Front/internal/config"
	"github.com/archi0001/CTF_Platform_New_Front/internal/models"
	"github.com/archi0001/CTF_Platform_New_Front/internal/repository"
	pkgErrors "github.com/archi0001/CTF_Platform_New_Front/pkg/errors"
	"golang.org/x/crypto/bcrypt"

	//"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type AuthService struct {
	userRepo *repository.UserRepository
	cfg      *config.Config
}

func NewAuthService(userRepo *repository.UserRepository, cfg *config.Config) *AuthService {
	return &AuthService{
		userRepo: userRepo,
		cfg:      cfg,
	}
}

type Claims struct {
	Role   string `json:"role"`
	UserID uint   `json:"user_id"`
	jwt.RegisteredClaims
}

// Register регистрирует нового пользователя
func (s *AuthService) Register(ctx context.Context, req *models.RegisterRequest) (*models.User, string, error) {
	// Проверяем существование пользователя с таким email
	existingUser, err := s.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		return nil, "", pkgErrors.Wrap(err, "failed to check existing user")
	}
	if existingUser != nil {
		return nil, "", pkgErrors.New("user with this email already exists")
	}

	// Проверяем существование пользователя с таким никнеймом
	existingUser, err = s.userRepo.GetByNickname(ctx, req.Nickname)
	if err != nil {
		return nil, "", pkgErrors.Wrap(err, "failed to check existing nickname")
	}
	if existingUser != nil {
		return nil, "", pkgErrors.New("user with this nickname already exists")
	}

	// Хешируем пароль
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, "", pkgErrors.Wrap(err, "failed to hash password")
	}
	user := &models.User{
		Nickname: req.Nickname,

		Email:        req.Email,
		University:   req.University,
		Status:       models.UserStatusActive,
		PasswordHash: string(hashedPassword),
	}

	// Создаем пользователя
	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, "", pkgErrors.Wrap(err, "failed to create user")
	}

	// Генерируем токен
	token, err := s.generateToken(user.ID, "user")
	if err != nil {
		return nil, "", pkgErrors.Wrap(err, "failed to generate token")
	}

	return user, token, nil
}

// Login аутентифицирует пользователя
func (s *AuthService) Login(ctx context.Context, req *models.LoginRequest) (*models.User, string, error) {
	user, err := s.userRepo.GetByNicknameOrEmail(ctx, req.Nickname)
	if err != nil {
		return nil, "", pkgErrors.Wrap(err, "failed to get user by Nickname or Email")
	}
	if user == nil {
		return nil, "", pkgErrors.New("invalid credentials")
	}

	//ПРОВЕРКА ПАРОЛЯ
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password))
	if err != nil {
		return nil, "", pkgErrors.New("invalid credentials")
	}

	if user.Status != models.UserStatusActive {
		return nil, "", pkgErrors.New("user account is not active")
	}

	role := string(user.Role)
	if role == "" {
		role = "user"
	}

	token, err := s.generateToken(user.ID, role)
	if err != nil {
		return nil, "", pkgErrors.Wrap(err, "failed to generate token")
	}

	return user, token, nil
}

// ValidateToken валидирует JWT токен
func (s *AuthService) ValidateToken(tokenString string) (*Claims, error) {
	tokenString = strings.TrimPrefix(tokenString, "Bearer ")
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, pkgErrors.Newf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.cfg.JWTSecret), nil
	})
	if err != nil {
		return nil, pkgErrors.Wrap(err, "failed to parse token")
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, pkgErrors.New("invalid token")
}

// RefreshToken обновляет токен
func (s *AuthService) RefreshToken(ctx context.Context, userID uint) (string, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return "", pkgErrors.Wrap(err, "failed to get user")
	}
	role := string(user.Role)
	if role == "" {
		role = "user"
	}
	return s.generateToken(userID, role)
}

func (s *AuthService) generateToken(userID uint, role string) (string, error) {
	claims := Claims{
		UserID: userID,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(s.cfg.JWTExpirationHours) * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "ctfguap",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.cfg.JWTSecret))
}
