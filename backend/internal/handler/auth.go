package handler

import (
	"net/http"
	"strings"

	"github.com/dioeng/ecommerce-challenge/internal/commons"
	"github.com/dioeng/ecommerce-challenge/internal/domain"
	"github.com/dioeng/ecommerce-challenge/internal/ports/usecase"
)

type AuthHandler struct {
	svc usecase.Auth
}

func NewAuthHandler(svc usecase.Auth) *AuthHandler {
	return &AuthHandler{svc: svc}
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginResponse struct {
	Token string      `json:"token"`
	User  domain.User `json:"user"`
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	user, token, err := h.svc.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, loginResponse{Token: token, User: user})
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	header := r.Header.Get(commons.HeaderAuthorization)
	if !strings.HasPrefix(header, commons.BearerPrefix) {
		writeError(w, commons.ErrMissingBearer)
		return
	}
	user, err := h.svc.Verify(r.Context(), strings.TrimPrefix(header, commons.BearerPrefix))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, user)
}
