package httpserver

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

type ErrorBody struct {
	Error string `json:"error"`
}

func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if v == nil {
		return
	}
	_ = json.NewEncoder(w).Encode(v)
}

func WriteError(w http.ResponseWriter, status int, err error) {
	msg := "внутренняя ошибка"
	if err != nil {
		msg = err.Error()
	}
	WriteJSON(w, status, ErrorBody{Error: msg})
}

func DecodeJSON(r *http.Request, dst any) error {
	if r.Body == nil {
		return errors.New("пустое тело запроса")
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("некорректный JSON")
	}
	return nil
}

func OwnerID(r *http.Request) string {
	owner := strings.TrimSpace(r.Header.Get("X-Owner-Id"))
	if owner == "" {
		return "demo"
	}
	return owner
}

func StatusFrom(err error) int {
	if err == nil {
		return http.StatusOK
	}
	msg := strings.ToLower(err.Error())
	switch {
	case strings.Contains(msg, "not found"),
		strings.Contains(msg, "не найден"):
		return http.StatusNotFound
	case strings.Contains(msg, "already exists"),
		strings.Contains(msg, "already completed"),
		strings.Contains(msg, "уже существует"),
		strings.Contains(msg, "уже выполнен"):
		return http.StatusConflict
	case strings.Contains(msg, "required"),
		strings.Contains(msg, "invalid"),
		strings.Contains(msg, "must "),
		strings.Contains(msg, "укажите"),
		strings.Contains(msg, "недопустим"),
		strings.Contains(msg, "некорректн"),
		strings.Contains(msg, "должен"),
		strings.Contains(msg, "должно"),
		strings.Contains(msg, "должна"),
		strings.Contains(msg, "пустое"):
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}
