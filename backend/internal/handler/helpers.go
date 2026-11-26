package handler

import (
	"net/http"

	"github.com/dioeng/ecommerce-challenge/internal/commons"
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	commons.WriteJSON(w, status, v)
}

func writeError(w http.ResponseWriter, err error) {
	commons.WriteAppError(w, err)
}

func decodeJSON(r *http.Request, dst any) error {
	return commons.DecodeJSON(r, dst)
}
