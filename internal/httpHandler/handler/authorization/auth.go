package authorization

import (
	"encoding/json"
	"github.com/DeMarDeXis/VProj/internal/httpHandler/handler/httplib"
	"github.com/DeMarDeXis/VProj/internal/model"
	"github.com/DeMarDeXis/VProj/internal/service"
	"log/slog"
	"net/http"
)

type AuthHTTP struct {
	service service.Auth
	logg    *slog.Logger
}

func New(authService service.Auth, logg *slog.Logger) *AuthHTTP {
	return &AuthHTTP{
		service: authService,
		logg:    logg,
	}
}

// @Summary SignUp
// @Description create account in system
// @Tags Authorization
// @Accept json
// @Produce json
// @Param input body model.User true "account info"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} httplib.NewErrorResponse
// @Failure 500 {object} httplib.NewErrorResponse
// @Router /auth/sign-up [post]
func (ah *AuthHTTP) SignUp(w http.ResponseWriter, r *http.Request) {
	var input model.User

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		httplib.NewErrorResponse(w, ah.logg, http.StatusBadRequest, err.Error())
		return
	}

	if err := input.Validate(); err != nil {
		httplib.NewErrorResponse(w, ah.logg, http.StatusBadRequest, err.Error())
		return
	}

	id, err := ah.service.CreateUser(input)
	if err != nil {
		httplib.NewErrorResponse(w, ah.logg, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	response := map[string]interface{}{"id": id}
	json.NewEncoder(w).Encode(response)
}

type signInInput struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// @Summary SignIn
// @Description get token for account
// @Tags Authorization
// @Accept json
// @Produce json
// @Param input body signInInput true "Credentials"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} httplib.NewErrorResponse
// @Failure 500 {object} httplib.NewErrorResponse
// @Router /auth/sign-in [post]
func (ah *AuthHTTP) SignIn(w http.ResponseWriter, r *http.Request) {
	var input signInInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		httplib.NewErrorResponse(w, ah.logg, http.StatusBadRequest, err.Error())
		return
	}
	token, err := ah.service.GenerateToken(input.Username, input.Password)
	if err != nil {
		httplib.NewErrorResponse(w, ah.logg, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	response := map[string]interface{}{"token": token}
	json.NewEncoder(w).Encode(response)
}
