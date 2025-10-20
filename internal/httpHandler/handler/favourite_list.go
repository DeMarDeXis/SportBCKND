package handler

import (
	"encoding/json"
	"github.com/DeMarDeXis/VProj/internal/httpHandler/handler/httplib"
	"github.com/go-chi/chi"
	"net/http"
	"strconv"
)

// @Summary Add team to favourite list
// @Description Add team to favourite list for user, which is authenticated
// @Tags favourite
// @Accept json
// @Produce json
// @Param id path int true "Team ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} httplib.NewErrorResponse
// @Router /app/add_favourite_team/{id} [post]
func (h *Handler) addTeamFavourite(w http.ResponseWriter, r *http.Request) {
	userID, err := h.getUserId(r)
	if err != nil {
		httplib.NewErrorResponse(w, h.logg, http.StatusInternalServerError, err.Error())
		return
	}

	teamID, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httplib.NewErrorResponse(w, h.logg, http.StatusBadRequest, err.Error())
		return
	}

	createTeamID, err := h.service.FavouriteList.AddTeam(userID, teamID)
	if err != nil {
		httplib.NewErrorResponse(w, h.logg, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Conent-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	response := map[string]interface{}{"id": createTeamID}
	json.NewEncoder(w).Encode(response)
}

// @Summary Delete team from favourite list
// @Description Delete team from favourite list for user, which is authenticated
// @Tags favourite
// @Accept json
// @Produce json
// @Param id path int true "Team ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} httplib.NewErrorResponse
// @Router /app/del_favourite_team/{id} [post]
func (h *Handler) deleteTeamFavourite(w http.ResponseWriter, r *http.Request) {
	userID, err := h.getUserId(r)
	if err != nil {
		httplib.NewErrorResponse(w, h.logg, http.StatusInternalServerError, err.Error())
		return
	}

	teamID, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httplib.NewErrorResponse(w, h.logg, http.StatusBadRequest, err.Error())
		return
	}

	deletedTeamID, err := h.service.FavouriteList.DeleteTeam(userID, teamID)
	if err != nil {
		httplib.NewErrorResponse(w, h.logg, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Conent-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	response := map[string]interface{}{"id": deletedTeamID}
	json.NewEncoder(w).Encode(response)
}
