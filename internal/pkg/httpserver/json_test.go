package httpserver

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestWriteJSONAndError(t *testing.T) {
	w := httptest.NewRecorder()
	WriteJSON(w, http.StatusOK, map[string]string{"ok": "yes"})
	require.Equal(t, "application/json; charset=utf-8", w.Header().Get("Content-Type"))
	var body map[string]string
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	require.Equal(t, "yes", body["ok"])

	w = httptest.NewRecorder()
	WriteJSON(w, http.StatusNoContent, nil)
	require.Equal(t, http.StatusNoContent, w.Code)

	w = httptest.NewRecorder()
	WriteError(w, http.StatusBadRequest, errors.New("укажите название"))
	require.Contains(t, w.Body.String(), "укажите название")

	w = httptest.NewRecorder()
	WriteError(w, 500, nil)
	require.Contains(t, w.Body.String(), "внутренняя ошибка")
}

func TestDecodeJSON(t *testing.T) {
	var dst struct {
		Name string `json:"name"`
	}
	r := httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(`{"name":"a"}`))
	require.NoError(t, DecodeJSON(r, &dst))
	require.Equal(t, "a", dst.Name)

	r = httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(`{"nope":1}`))
	require.Error(t, DecodeJSON(r, &dst))

	r = httptest.NewRequest(http.MethodPost, "/", nil)
	r.Body = nil
	require.Error(t, DecodeJSON(r, &dst))
}

func TestOwnerAndStatus(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	require.Equal(t, "demo", OwnerID(r))
	r.Header.Set("X-Owner-Id", "alice")
	require.Equal(t, "alice", OwnerID(r))

	require.Equal(t, 200, StatusFrom(nil))
	require.Equal(t, 404, StatusFrom(errors.New("tank not found")))
	require.Equal(t, 404, StatusFrom(errors.New("аквариум не найден")))
	require.Equal(t, 409, StatusFrom(errors.New("already exists")))
	require.Equal(t, 409, StatusFrom(errors.New("аквариум уже существует")))
	require.Equal(t, 409, StatusFrom(errors.New("задача уже выполнена")))
	require.Equal(t, 400, StatusFrom(errors.New("name is required")))
	require.Equal(t, 400, StatusFrom(errors.New("укажите название")))
	require.Equal(t, 400, StatusFrom(errors.New("invalid ph")))
	require.Equal(t, 400, StatusFrom(errors.New("недопустимое значение pH")))
	require.Equal(t, 400, StatusFrom(errors.New("count must be > 0")))
	require.Equal(t, 400, StatusFrom(errors.New("количество должно быть больше 0")))
	require.Equal(t, 400, StatusFrom(errors.New("некорректный JSON")))
	require.Equal(t, 500, StatusFrom(errors.New("boom")))
}
