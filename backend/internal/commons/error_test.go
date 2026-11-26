package commons

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAppErrorIsAndNormalizeTableDriven(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantCode   string
		wantStatus int
	}{
		{name: "sentinel unauthorized", err: ErrUnauthorized, wantCode: CodeUnauthorized, wantStatus: http.StatusUnauthorized},
		{name: "wrapped product not found", err: Wrap(ErrProductNotFound, errors.New("mongo")), wantCode: CodeProductNotFound, wantStatus: http.StatusNotFound},
		{name: "with message stock", err: WithMessagef(ErrInsufficientStock, "insufficient stock for sku %s", "ABC"), wantCode: CodeInsufficientStock, wantStatus: http.StatusBadRequest},
		{name: "unknown maps to internal", err: errors.New("boom"), wantCode: CodeInternal, wantStatus: http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Normalize(tt.err)
			if got.Code != tt.wantCode {
				t.Errorf("Code = %q; want %q", got.Code, tt.wantCode)
			}
			if got.HTTPStatus != tt.wantStatus {
				t.Errorf("HTTPStatus = %d; want %d", got.HTTPStatus, tt.wantStatus)
			}
		})
	}
}

func TestErrorsIsMatchesByCode(t *testing.T) {
	err := WithMessage(ErrProductNotFound, "custom product missing")
	if !errors.Is(err, ErrProductNotFound) {
		t.Fatal("expected errors.Is to match by code")
	}
	if errors.Is(err, ErrOrderNotFound) {
		t.Fatal("did not expect order not found match")
	}
}

func TestNilAppErrorAndErrorLog(t *testing.T) {
	var app *AppError
	if app.Error() != MsgInternal {
		t.Fatalf("nil error string %q", app.Error())
	}
	if ErrUnauthorized.Error() == "" {
		t.Fatal("expected a message")
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	Error(log, context.Background(), "evt", errors.New("boom"))
	Error(nil, context.Background(), "evt", errors.New("boom"))
	rec := httptest.NewRecorder()
	WriteAppErrorLog(rec, log, ErrUnauthorized, "evt")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status %d", rec.Code)
	}
	WriteAppErrorLog(httptest.NewRecorder(), nil, ErrUnauthorized, "evt")
}

func TestErrorEdgeCases(t *testing.T) {
	if got := WithMessage(nil, "plain"); got.Code != CodeInternal || got.Message != "plain" {
		t.Fatalf("WithMessage nil = %+v", got)
	}
	if got := Wrap(nil, errors.New("x")); got.Code != CodeInternal || got.Unwrap() != nil {
		t.Fatalf("Wrap nil = %+v", got)
	}
	if Normalize(nil) != nil {
		t.Fatal("expected nil normalize")
	}
	blank := &AppError{Code: CodeInternal, Message: "x"}
	if got := Normalize(blank); got.HTTPStatus != http.StatusInternalServerError {
		t.Fatalf("status %d", got.HTTPStatus)
	}
	var app *AppError
	if app.Is(ErrInternal) || ErrInternal.Is(nil) || ErrInternal.Is(errors.New("x")) {
		t.Fatal("unexpected Is match")
	}
	if app.Payload().Error.Code != CodeInternal {
		t.Fatal("nil payload")
	}
	if got := WithReturnBase(context.Background(), "  "); ReturnBase(got) != "" {
		t.Fatal("expected the original context")
	}
}
