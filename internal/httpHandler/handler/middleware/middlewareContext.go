package middleware

import (
	"errors"
	"github.com/DeMarDeXis/VProj/internal/httpHandler/handler/httplib"
	"net/http"
)

func GetUserID(r *http.Request) (int, error) {
	id, ok := r.Context().Value(httplib.UserIDKeyCTX).(int)
	if !ok {
		return 0, errors.New("user id not found")
	}

	return id, nil
}

func GetUserRole(r *http.Request) (string, error) {
	role, ok := r.Context().Value(httplib.UserRoleKeyCTX).(string)
	if !ok {
		return "", errors.New("user role not found")
	}
	return role, nil
}
