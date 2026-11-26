package commons

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set(HeaderContentType, ContentTypeJSON)
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func WriteAppError(w http.ResponseWriter, err error) {
	app := Normalize(err)
	WriteJSON(w, app.HTTPStatus, app.Payload())
}

func WriteAppErrorLog(w http.ResponseWriter, log *slog.Logger, err error, event string, attrs ...any) {
	app := Normalize(err)
	if log != nil {
		fields := append([]any{
			LogAttrCode, app.Code,
			LogAttrError, app.Message,
			LogAttrStatus, app.HTTPStatus,
		}, attrs...)
		log.Error(event, fields...)
	}
	WriteJSON(w, app.HTTPStatus, app.Payload())
}

func DecodeJSON(r *http.Request, dst any) error {
	defer r.Body.Close()
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return ErrInvalidJSON
	}
	return nil
}
