package commons

import (
	"errors"
	"fmt"
	"net/http"
)

const (
	CodeUnauthorized        = "UNAUTHORIZED"
	CodeForbidden           = "FORBIDDEN"
	CodeInvalidJSON         = "INVALID_JSON"
	CodeValidation          = "VALIDATION_ERROR"
	CodeNotFound            = "NOT_FOUND"
	CodeConflict            = "CONFLICT"
	CodeInsufficientStock   = "INSUFFICIENT_STOCK"
	CodeDatabaseUnavailable = "DATABASE_UNAVAILABLE"
	CodeInternal            = "INTERNAL_ERROR"
	CodeMissingBearer       = "MISSING_BEARER_TOKEN"
	CodeInvalidToken        = "INVALID_TOKEN"
	CodeLoginRequired       = "LOGIN_REQUIRED"
	CodeProductNotFound     = "PRODUCT_NOT_FOUND"
	CodeOrderNotFound       = "ORDER_NOT_FOUND"
	CodeSKUConflict         = "SKU_ALREADY_EXISTS"
)

const (
	MsgUnauthorized        = "unauthorized"
	MsgForbidden           = "admin access required"
	MsgInvalidJSON         = "invalid json body"
	MsgNotFound            = "resource not found"
	MsgConflict            = "resource conflict"
	MsgInsufficientStock   = "insufficient stock"
	MsgDatabaseUnavailable = "database unavailable"
	MsgInternal            = "internal server error"
	MsgMissingBearer       = "missing bearer token"
	MsgInvalidToken        = "invalid token"
	MsgLoginRequired       = "authentication required"
	MsgProductNotFound     = "product not found"
	MsgOrderNotFound       = "order not found"
	MsgSKUConflict         = "sku already exists"
	MsgSKURequired         = "sku is required"
	MsgNameRequired        = "name is required"
	MsgSKUUnsafe           = "sku contains unsafe content"
	MsgPriceInvalid        = "price must be >= 0"
	MsgStockInvalid        = "stock must be >= 0"
	MsgWeightInvalid       = "weight_kg must be >= 0"
	MsgIdempotencyRequired = "idempotency_key is required"
	MsgItemsRequired       = "items are required"
	MsgQuantityInvalid     = "quantity must be > 0"
	MsgValidationError     = "validation error"
)

type AppError struct {
	Code       string `json:"code"`
	Message    string `json:"message"`
	HTTPStatus int    `json:"-"`
	cause      error
}

func (e *AppError) Error() string {
	if e == nil {
		return MsgInternal
	}
	return e.Message
}

func (e *AppError) Unwrap() error { return e.cause }

func (e *AppError) Is(target error) bool {
	t, ok := target.(*AppError)
	if !ok || e == nil || t == nil {
		return false
	}
	return e.Code == t.Code
}

type ErrorPayload struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type ErrorResponse struct {
	Error ErrorPayload `json:"error"`
}

func New(code, message string, status int) *AppError {
	return &AppError{Code: code, Message: message, HTTPStatus: status}
}

func WithMessage(base *AppError, message string) *AppError {
	if base == nil {
		return New(CodeInternal, message, http.StatusInternalServerError)
	}
	return &AppError{Code: base.Code, Message: message, HTTPStatus: base.HTTPStatus, cause: base.cause}
}

func Wrap(base *AppError, cause error) *AppError {
	if base == nil {
		return New(CodeInternal, MsgInternal, http.StatusInternalServerError)
	}
	return &AppError{Code: base.Code, Message: base.Message, HTTPStatus: base.HTTPStatus, cause: cause}
}

func WithMessagef(base *AppError, format string, args ...any) *AppError {
	return WithMessage(base, fmt.Sprintf(format, args...))
}

var (
	ErrUnauthorized        = New(CodeUnauthorized, MsgUnauthorized, http.StatusUnauthorized)
	ErrForbidden           = New(CodeForbidden, MsgForbidden, http.StatusForbidden)
	ErrInvalidJSON         = New(CodeInvalidJSON, MsgInvalidJSON, http.StatusBadRequest)
	ErrValidation          = New(CodeValidation, MsgValidationError, http.StatusBadRequest)
	ErrNotFound            = New(CodeNotFound, MsgNotFound, http.StatusNotFound)
	ErrConflict            = New(CodeConflict, MsgConflict, http.StatusConflict)
	ErrInsufficientStock   = New(CodeInsufficientStock, MsgInsufficientStock, http.StatusBadRequest)
	ErrDatabaseUnavailable = New(CodeDatabaseUnavailable, MsgDatabaseUnavailable, http.StatusServiceUnavailable)
	ErrInternal            = New(CodeInternal, MsgInternal, http.StatusInternalServerError)
	ErrMissingBearer       = New(CodeMissingBearer, MsgMissingBearer, http.StatusUnauthorized)
	ErrInvalidToken        = New(CodeInvalidToken, MsgInvalidToken, http.StatusUnauthorized)
	ErrLoginRequired       = New(CodeLoginRequired, MsgLoginRequired, http.StatusUnauthorized)
	ErrProductNotFound     = New(CodeProductNotFound, MsgProductNotFound, http.StatusNotFound)
	ErrOrderNotFound       = New(CodeOrderNotFound, MsgOrderNotFound, http.StatusNotFound)
	ErrSKUConflict         = New(CodeSKUConflict, MsgSKUConflict, http.StatusConflict)

	ErrSKURequired         = New(CodeValidation, MsgSKURequired, http.StatusBadRequest)
	ErrNameRequired        = New(CodeValidation, MsgNameRequired, http.StatusBadRequest)
	ErrSKUUnsafe           = New(CodeValidation, MsgSKUUnsafe, http.StatusBadRequest)
	ErrPriceInvalid        = New(CodeValidation, MsgPriceInvalid, http.StatusBadRequest)
	ErrStockInvalid        = New(CodeValidation, MsgStockInvalid, http.StatusBadRequest)
	ErrWeightInvalid       = New(CodeValidation, MsgWeightInvalid, http.StatusBadRequest)
	ErrIdempotencyRequired = New(CodeValidation, MsgIdempotencyRequired, http.StatusBadRequest)
	ErrItemsRequired       = New(CodeValidation, MsgItemsRequired, http.StatusBadRequest)
	ErrQuantityInvalid     = New(CodeValidation, MsgQuantityInvalid, http.StatusBadRequest)
)

func AsAppError(err error) (*AppError, bool) {
	var app *AppError
	if errors.As(err, &app) {
		return app, true
	}
	return nil, false
}

func Normalize(err error) *AppError {
	if err == nil {
		return nil
	}
	if app, ok := AsAppError(err); ok {
		if app.HTTPStatus == 0 {
			cp := *app
			cp.HTTPStatus = http.StatusInternalServerError
			return &cp
		}
		return app
	}
	return Wrap(ErrInternal, err)
}

func (e *AppError) Payload() ErrorResponse {
	if e == nil {
		return ErrInternal.Payload()
	}
	return ErrorResponse{Error: ErrorPayload{Code: e.Code, Message: e.Message}}
}
