package service

import (
	"context"
	"errors"
	"log/slog"
	"strings"

	"github.com/dioeng/ecommerce-challenge/internal/auth"
	"github.com/dioeng/ecommerce-challenge/internal/commons"
	"github.com/dioeng/ecommerce-challenge/internal/domain"
	portsrepo "github.com/dioeng/ecommerce-challenge/internal/ports/repository"
	portsservice "github.com/dioeng/ecommerce-challenge/internal/ports/service"
)

type AuthService struct {
	users  portsrepo.User
	tokens portsservice.Token
	log    *slog.Logger
}

func NewAuthService(users portsrepo.User, tokens portsservice.Token, log *slog.Logger) *AuthService {
	return &AuthService{users: users, tokens: tokens, log: log}
}

func (s *AuthService) Login(ctx context.Context, email, password string) (domain.User, string, error) {
	email = strings.TrimSpace(email)
	if email == "" || password == "" {
		commons.Warn(s.log, ctx, commons.LogEventAuthLoginFailed, commons.ErrValidation, commons.LogAttrReason, "missing credentials")
		return domain.User{}, "", commons.WithMessage(commons.ErrValidation, "email and password are required")
	}
	user, err := s.users.FindByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, commons.ErrNotFound) {
			commons.Warn(s.log, ctx, commons.LogEventAuthLoginFailed, commons.ErrUnauthorized, commons.LogAttrReason, "credentials rejected")
			return domain.User{}, "", commons.WithMessage(commons.ErrUnauthorized, "invalid email or password")
		}
		commons.Error(s.log, ctx, commons.LogEventAuthLoginFailed, err, commons.LogAttrReason, "user lookup failed")
		return domain.User{}, "", commons.Normalize(err)
	}
	if !auth.CheckPassword(user.PasswordHash, password) {
		commons.Warn(s.log, ctx, commons.LogEventAuthLoginFailed, commons.ErrUnauthorized, commons.LogAttrReason, "credentials rejected")
		return domain.User{}, "", commons.WithMessage(commons.ErrUnauthorized, "invalid email or password")
	}
	token, err := s.tokens.Issue(user)
	if err != nil {
		commons.Error(s.log, ctx, commons.LogEventAuthLoginFailed, err, commons.LogAttrReason, "token issue failed")
		return domain.User{}, "", commons.ErrInternal
	}
	return user, token, nil
}

func (s *AuthService) Verify(ctx context.Context, token string) (domain.User, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		commons.Warn(s.log, ctx, commons.LogEventAuthVerifyFailed, commons.ErrUnauthorized, commons.LogAttrReason, "missing token")
		return domain.User{}, commons.ErrUnauthorized
	}
	claims, err := s.tokens.Parse(token)
	if err != nil {
		commons.Warn(s.log, ctx, commons.LogEventAuthVerifyFailed, commons.ErrInvalidToken, commons.LogAttrReason, "token rejected")
		return domain.User{}, commons.ErrInvalidToken
	}
	user, err := s.users.FindByID(ctx, claims.UserID)
	if err != nil {
		if errors.Is(err, commons.ErrNotFound) {
			if strings.HasPrefix(claims.Issuer, "https://securetoken.google.com/") && claims.UserID != "" {
				name := strings.TrimSpace(claims.Name)
				if name == "" && claims.Email != "" {
					name = strings.Split(claims.Email, "@")[0]
				}
				if name == "" {
					name = "Guest"
				}
				return domain.User{ID: claims.UserID, Email: claims.Email, Name: name, Role: claims.Role}, nil
			}
			commons.Warn(s.log, ctx, commons.LogEventAuthVerifyFailed, commons.ErrUnauthorized, commons.LogAttrReason, "user no longer exists")
			return domain.User{}, commons.ErrUnauthorized
		}
		commons.Error(s.log, ctx, commons.LogEventAuthVerifyFailed, err, commons.LogAttrReason, "user lookup failed")
		return domain.User{}, commons.Normalize(err)
	}
	return user, nil
}
