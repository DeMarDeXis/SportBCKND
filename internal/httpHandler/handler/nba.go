package handler

import (
	"encoding/json"
	"net/http"
)

func (h *Handler) getNBATeams(w http.ResponseWriter, r *http.Request) {
	teams, err := h.service.NBAList.GetTeams()
	if err != nil {
		newErrorResponse(w, h.logg, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(teams)
}
