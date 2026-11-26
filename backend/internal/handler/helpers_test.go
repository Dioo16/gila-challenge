package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dioeng/ecommerce-challenge/internal/commons"
)

func TestWriteJSONAndError(t *testing.T) {
	rec := httptest.NewRecorder()
	writeJSON(rec, http.StatusCreated, map[string]string{"ok": "1"})
	if rec.Code != http.StatusCreated {
		t.Fatalf("status %d", rec.Code)
	}
	if rec.Header().Get(commons.HeaderContentType) != commons.ContentTypeJSON {
		t.Fatal("expected json content type")
	}

	rec = httptest.NewRecorder()
	writeError(rec, commons.WithMessage(commons.ErrValidation, "nope"))
	var body commons.ErrorResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	if body.Error.Message != "nope" || body.Error.Code != commons.CodeValidation {
		t.Fatalf("unexpected body %#v", body)
	}
}

func TestDecodeJSON(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(`{"email":"a@b.com"}`))
	var dst struct {
		Email string `json:"email"`
	}
	if err := decodeJSON(req, &dst); err != nil {
		t.Fatal(err)
	}
	if dst.Email != "a@b.com" {
		t.Fatalf("got %q", dst.Email)
	}
}
