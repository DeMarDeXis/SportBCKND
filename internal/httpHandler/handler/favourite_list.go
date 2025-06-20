package handler

import (
	"encoding/json"
	"github.com/go-chi/chi"
	"net/http"
	"strconv"
)

func (h *Handler) addTeamFavourite(w http.ResponseWriter, r *http.Request) {
	userID, err := h.getUserId(r)
	if err != nil {
		newErrorResponse(w, h.logg, http.StatusInternalServerError, err.Error())
		return
	}

	teamID, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		newErrorResponse(w, h.logg, http.StatusBadRequest, err.Error())
		return
	}

	createTeamID, err := h.service.FavouriteList.AddTeam(userID, teamID)
	if err != nil {
		newErrorResponse(w, h.logg, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Conent-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	response := map[string]interface{}{"id": createTeamID}
	json.NewEncoder(w).Encode(response)
}

func (h *Handler) deleteTeamFavourite(w http.ResponseWriter, r *http.Request) {
	userID, err := h.getUserId(r)
	if err != nil {
		newErrorResponse(w, h.logg, http.StatusInternalServerError, err.Error())
		return
	}

	teamID, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		newErrorResponse(w, h.logg, http.StatusBadRequest, err.Error())
		return
	}

	deletedTeamID, err := h.service.FavouriteList.DeleteTeam(userID, teamID)
	if err != nil {
		newErrorResponse(w, h.logg, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Conent-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	response := map[string]interface{}{"id": deletedTeamID}
	json.NewEncoder(w).Encode(response)
}
