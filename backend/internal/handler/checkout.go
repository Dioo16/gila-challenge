package handler

import (
	"errors"
	"net/http"
	"net/url"

	"github.com/dioeng/ecommerce-challenge/internal/commons"
	"github.com/dioeng/ecommerce-challenge/internal/domain"
	"github.com/dioeng/ecommerce-challenge/internal/middleware"
	"github.com/dioeng/ecommerce-challenge/internal/ports/usecase"
	"github.com/go-chi/chi/v5"
)

type CheckoutHandler struct {
	svc          usecase.Checkout
	providerName string
}

func NewCheckoutHandler(svc usecase.Checkout, providerName string) *CheckoutHandler {
	return &CheckoutHandler{svc: svc, providerName: providerName}
}

func (h *CheckoutHandler) Config(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		commons.JSONFieldProvider: h.providerName,
	})
}

func actorFrom(r *http.Request) (domain.Actor, bool) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		return domain.Actor{}, false
	}
	return domain.Actor{UserID: claims.UserID, Email: claims.Email, Name: claims.Name, Role: claims.Role}, true
}

func (h *CheckoutHandler) Checkout(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorFrom(r)
	if !ok {
		writeError(w, commons.ErrLoginRequired)
		return
	}
	var req domain.CheckoutRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	if req.IdempotencyKey == "" {
		req.IdempotencyKey = r.Header.Get(commons.HeaderIdempotencyKey)
	}
	ctx := r.Context()
	if base := storeReturnBase(r.Header.Get("Origin")); base != "" {
		ctx = commons.WithReturnBase(ctx, base)
	}
	resp, err := h.svc.Checkout(ctx, actor, req)
	if err != nil {
		if errors.Is(err, commons.ErrNotFound) {
			writeError(w, commons.ErrProductNotFound)
			return
		}
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func storeReturnBase(origin string) string {
	parsed, err := url.Parse(origin)
	if err != nil || parsed.Scheme != "http" {
		return ""
	}
	if parsed.Hostname() != "localhost" && parsed.Hostname() != "127.0.0.1" {
		return ""
	}
	if parsed.Port() != "5173" && parsed.Port() != "5174" {
		return ""
	}
	return parsed.Scheme + "://" + parsed.Host
}

func (h *CheckoutHandler) Confirm(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorFrom(r)
	if !ok {
		writeError(w, commons.ErrLoginRequired)
		return
	}
	order, err := h.svc.Confirm(r.Context(), actor, chi.URLParam(r, commons.PathParamID))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, order)
}

func (h *CheckoutHandler) Refund(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorFrom(r)
	if !ok {
		writeError(w, commons.ErrLoginRequired)
		return
	}
	order, err := h.svc.Refund(r.Context(), actor, chi.URLParam(r, commons.PathParamID))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, order)
}

func (h *CheckoutHandler) Rate(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorFrom(r)
	if !ok {
		writeError(w, commons.ErrLoginRequired)
		return
	}
	var body struct {
		ProductID string `json:"product_id"`
		Rating    int    `json:"rating"`
		Comment   string `json:"comment"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, err)
		return
	}
	order, err := h.svc.Rate(r.Context(), actor, chi.URLParam(r, commons.PathParamID), body.ProductID, body.Rating, body.Comment)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, order)
}

func (h *CheckoutHandler) ListOrders(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorFrom(r)
	if !ok {
		writeError(w, commons.ErrLoginRequired)
		return
	}
	orders, err := h.svc.ListOrders(r.Context(), actor)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, orders)
}

func (h *CheckoutHandler) GetOrder(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorFrom(r)
	if !ok {
		writeError(w, commons.ErrLoginRequired)
		return
	}
	order, err := h.svc.GetOrder(r.Context(), actor, chi.URLParam(r, commons.PathParamID))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, order)
}

func (h *CheckoutHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorFrom(r)
	if !ok {
		writeError(w, commons.ErrLoginRequired)
		return
	}
	order, err := h.svc.Cancel(r.Context(), actor, chi.URLParam(r, commons.PathParamID))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, order)
}
