package handler

import (
	"encoding/json"
	"github.com/DeMarDeXis/VProj/internal/httpHandler/handler/httplib"
	middlewareContext "github.com/DeMarDeXis/VProj/internal/httpHandler/handler/middleware"
	"github.com/go-chi/chi/v5"
	"net/http"
	"strconv"
)

// @Summary Add team to favourite list
// @Description Add team to favourite list for user, which is authenticated
// @Tags favourite
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Team ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} httplib.ErrorResponseExample "Bad request"
// @Failure 401 {object} httplib.ErrorResponseExample "Unauthorized"
// @Failure 500 {object} httplib.ErrorResponseExample "Internal error"
// @Router /app/favourite_teams/add_team/{id} [post]
func (h *Handler) addTeamFavourite(w http.ResponseWriter, r *http.Request) {
	userID, err := middlewareContext.GetUserID(r)
	if err != nil {
		httplib.NewErrorResponse(w, h.logg, http.StatusInternalServerError, err.Error())
		return
	}

	paramID := chi.URLParam(r, "id")

	teamID, err := strconv.Atoi(paramID)
	if err != nil {
		httplib.NewErrorResponse(w, h.logg, http.StatusBadRequest, err.Error())
		return
	}

	createTeamID, err := h.service.FavouriteList.AddTeam(userID, teamID)
	if err != nil {
		httplib.NewErrorResponse(w, h.logg, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	response := map[string]interface{}{"id": createTeamID}
	json.NewEncoder(w).Encode(response)
}

// @Summary Delete team from favourite list
// @Description Delete team from favourite list for user, which is authenticated
// @Tags favourite
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Team ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} httplib.ErrorResponseExample "Bad request"
// @Failure 401 {object} httplib.ErrorResponseExample "Unauthorized"
// @Failure 500 {object} httplib.ErrorResponseExample "Internal error"
// @Router /app/favourite_teams/del_team/{id} [post]
func (h *Handler) deleteTeamFavourite(w http.ResponseWriter, r *http.Request) {
	userID, err := middlewareContext.GetUserID(r)
	if err != nil {
		httplib.NewErrorResponse(w, h.logg, http.StatusInternalServerError, err.Error())
		return
	}

	paramID := chi.URLParam(r, "id")

	teamID, err := strconv.Atoi(paramID)
	if err != nil {
		httplib.NewErrorResponse(w, h.logg, http.StatusBadRequest, err.Error())
		return
	}

	deletedTeamID, err := h.service.FavouriteList.DeleteTeam(userID, teamID)
	if err != nil {
		httplib.NewErrorResponse(w, h.logg, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	response := map[string]interface{}{"id": deletedTeamID}
	json.NewEncoder(w).Encode(response)
}

// @Summary Get all favourite teams using user ID
// @Description Get all favourite teams for user, which is authenticated
// @Tags favourite
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} []model.NHLTeamsOutput
// @Failure 401 {object} httplib.ErrorResponseExample "Unauthorized"
// @Failure 500 {object} httplib.ErrorResponseExample "Internal error"
// @Router /app/favourite_teams/get_teams [get]
func (h *Handler) getFavouriteTeamsByUser(w http.ResponseWriter, r *http.Request) {
	userID, err := middlewareContext.GetUserID(r)
	if err != nil {
		httplib.NewErrorResponse(w, h.logg, http.StatusInternalServerError, err.Error())
		return
	}

	teams, err := h.service.FavouriteList.GetTeamsByUser(userID)
	if err != nil {
		httplib.NewErrorResponse(w, h.logg, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(teams)
}
