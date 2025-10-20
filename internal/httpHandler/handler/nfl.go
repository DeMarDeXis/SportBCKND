package handler

import (
	"encoding/json"
	"github.com/DeMarDeXis/VProj/internal/httpHandler/handler/httplib"
	"net/http"
)

func (h *Handler) getNFLTeams(w http.ResponseWriter, r *http.Request) {
	teams, err := h.service.NFLList.GetTeams()
	if err != nil {
		httplib.NewErrorResponse(w, h.logg, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(teams)
}
