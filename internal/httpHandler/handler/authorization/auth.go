package authorization

import (
	"encoding/json"
	"github.com/DeMarDeXis/VProj/internal/httpHandler/handler/httplib"
	middlewareContext "github.com/DeMarDeXis/VProj/internal/httpHandler/handler/middleware"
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
// @Failure 400 {object} httplib.ErrorResponseExample "Bad request"
// @Failure 500 {object} httplib.ErrorResponseExample "Internal error"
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
// @Failure 400 {object} httplib.ErrorResponseExample "Bad request"
// @Failure 500 {object} httplib.ErrorResponseExample "Internal error"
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

// @Summary CreateRequestToAdminQueue
// @Description create request to admin queue
// @Tags Authorization
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param input body model.Admin true "admin info"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} httplib.ErrorResponseExample "Bad request"
// @Failure 401 {object} httplib.ErrorResponseExample "Unauthorized"
// @Failure 500 {object} httplib.ErrorResponseExample "Internal error"
// @Router /auth/admin/c_rqst_admin_queue [post]
func (ah *AuthHTTP) CreateRequestToAdminQueue(w http.ResponseWriter, r *http.Request) {
	var input model.Admin

	userID, err := middlewareContext.GetUserID(r)
	if err != nil {
		httplib.NewErrorResponse(w, ah.logg, http.StatusInternalServerError, err.Error())
		return
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		httplib.NewErrorResponse(w, ah.logg, http.StatusBadRequest, err.Error())
		return
	}

	if err := input.Validate(); err != nil {
		httplib.NewErrorResponse(w, ah.logg, http.StatusBadRequest, err.Error())
		return
	}

	id, err := ah.service.CreateRequestToAdminQueue(userID, input)
	if err != nil {
		httplib.NewErrorResponse(w, ah.logg, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	response := map[string]interface{}{"id": id}
	json.NewEncoder(w).Encode(response)
}

// @Summary GetAllAdminRequests
// @Description get all user request to change admin status(role)
// @Tags Authorization
// @Security BearerAuth
// @Accept json
// @Produce json
// @Success 200 {object} []model.UserAdminData
// @Failure 400 {object} httplib.ErrorResponseExample "Bad request"
// @Failure 401 {object} httplib.ErrorResponseExample "Unauthorized"
// @Failure 500 {object} httplib.ErrorResponseExample "Internal error"
// @Router /auth/admin/admin_actions/get_all_requests [get]
func (ah *AuthHTTP) GetAllAdminRequests(w http.ResponseWriter, r *http.Request) {
	reqs, err := ah.service.GetAllAdminRequests()
	if err != nil {
		httplib.NewErrorResponse(w, ah.logg, http.StatusInternalServerError, err.Error())
		return
	}

	if reqs == nil {
		httplib.NewStatusResponse(w, ah.logg, http.StatusOK, "No requests")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(reqs)
}
