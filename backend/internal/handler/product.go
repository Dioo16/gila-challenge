package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/dioeng/ecommerce-challenge/internal/commons"
	"github.com/dioeng/ecommerce-challenge/internal/domain"
	"github.com/dioeng/ecommerce-challenge/internal/ports/usecase"
	"github.com/go-chi/chi/v5"
)

type ProductHandler struct {
	svc usecase.Product
}

func NewProductHandler(svc usecase.Product) *ProductHandler {
	return &ProductHandler{svc: svc}
}

func (h *ProductHandler) List(w http.ResponseWriter, r *http.Request) {
	params := domain.ProductSearchParams{
		Query:    r.URL.Query().Get(commons.QueryQ),
		Category: r.URL.Query().Get(commons.QueryCategory),
		Page:     queryInt(r, commons.QueryPage, commons.DefaultProductPage),
		Limit:    queryInt(r, commons.QueryLimit, commons.DefaultProductLimit),
	}
	if v := r.URL.Query().Get(commons.QueryMinPrice); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			params.MinPrice = &f
		}
	}
	if v := r.URL.Query().Get(commons.QueryMaxPrice); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			params.MaxPrice = &f
		}
	}
	if v := r.URL.Query().Get(commons.QueryMinWeight); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil && f >= 0 {
			params.MinWeight = &f
		}
	}
	if v := r.URL.Query().Get(commons.QueryMaxWeight); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil && f >= 0 {
			params.MaxWeight = &f
		}
	}
	if v := r.URL.Query().Get(commons.QueryMinRating); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 1 && n <= 5 {
			params.MinRating = &n
		}
	}
	if r.URL.Query().Get(commons.QueryInStock) == commons.QueryTrue {
		t := true
		params.InStock = &t
	}

	res, err := h.svc.Search(r.Context(), params)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *ProductHandler) Categories(w http.ResponseWriter, r *http.Request) {
	cats, err := h.svc.Categories(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	if cats == nil {
		cats = []string{}
	}
	writeJSON(w, http.StatusOK, map[string]any{commons.JSONFieldCategories: cats})
}

func (h *ProductHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, commons.PathParamID)
	p, err := h.svc.Get(r.Context(), id)
	if errors.Is(err, commons.ErrNotFound) {
		writeError(w, commons.ErrProductNotFound)
		return
	}
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (h *ProductHandler) Create(w http.ResponseWriter, r *http.Request) {
	var in domain.ProductInput
	if err := decodeJSON(r, &in); err != nil {
		writeError(w, err)
		return
	}
	p, err := h.svc.Create(r.Context(), in)
	if errors.Is(err, commons.ErrConflict) {
		writeError(w, commons.ErrSKUConflict)
		return
	}
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, p)
}

func (h *ProductHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, commons.PathParamID)
	var in domain.ProductInput
	if err := decodeJSON(r, &in); err != nil {
		writeError(w, err)
		return
	}
	p, err := h.svc.Update(r.Context(), id, in)
	if errors.Is(err, commons.ErrNotFound) {
		writeError(w, commons.ErrProductNotFound)
		return
	}
	if errors.Is(err, commons.ErrConflict) {
		writeError(w, commons.ErrSKUConflict)
		return
	}
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (h *ProductHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, commons.PathParamID)
	err := h.svc.Delete(r.Context(), id)
	if errors.Is(err, commons.ErrNotFound) {
		writeError(w, commons.ErrProductNotFound)
		return
	}
	if err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func queryInt(r *http.Request, key string, fallback int) int {
	v := r.URL.Query().Get(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}
