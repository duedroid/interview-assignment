package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/dewdroid/interview-assignment/app/activitylog"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	jwtSecret     string
	jwtExpiration time.Duration
	activityLog   *activitylog.Service
}

func NewService(jwtSecret string, jwtExpiration time.Duration, activityLog *activitylog.Service) *Service {
	return &Service{
		jwtSecret:     jwtSecret,
		jwtExpiration: jwtExpiration,
		activityLog:   activityLog,
	}
}

func (s *Service) Login(ctx context.Context, req *LoginRequest) (*LoginResponse, error) {
	user, err := s.findByEmail(req.Email)
	if err != nil {
		return nil, ErrUserNotFound
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.HashedPassword), []byte(req.Password)); err != nil {
		return nil, ErrInvalidPassword
	}

	response, err := s.generateToken(user)
	if err != nil {
		return nil, err
	}

	_ = s.activityLog.LogActivity(ctx, user.ID, "LOGIN", "", "")

	return response, nil
}

func (s *Service) findByEmail(email string) (*UserEntity, error) {
	for _, user := range userData {
		if user.Email == email {
			return &user, nil
		}
	}
	return nil, errors.New("user not found")
}

func (s *Service) generateToken(user *UserEntity) (*LoginResponse, error) {
	now := time.Now()
	jwtToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Subject:   user.ID,
		ExpiresAt: jwt.NewNumericDate(now.Add(s.jwtExpiration)),
		IssuedAt:  jwt.NewNumericDate(now),
	}).SignedString([]byte(s.jwtSecret))
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	return &LoginResponse{
		AccessToken: jwtToken,
		TokenType:   "Bearer",
		ExpiresIn:   int(s.jwtExpiration.Seconds()),
	}, nil
}
