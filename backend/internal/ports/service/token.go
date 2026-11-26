package service

import (
	"github.com/dioeng/ecommerce-challenge/internal/auth"
	"github.com/dioeng/ecommerce-challenge/internal/domain"
)

type Token interface {
	Issue(user domain.User) (string, error)
	Parse(tokenStr string) (auth.Claims, error)
}
