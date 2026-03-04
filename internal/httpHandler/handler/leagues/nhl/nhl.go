package nhl

import (
	"encoding/json"
	"github.com/DeMarDeXis/VProj/internal/httpHandler/handler/httplib"
	"github.com/DeMarDeXis/VProj/internal/service"
	"github.com/go-chi/chi"
	"log/slog"
	"net/http"
	"strconv"
)

type NationalHockeyLeagueHTTP struct {
	service service.NHLList
	logg    *slog.Logger
}

func New(service service.NHLList, logg *slog.Logger) *NationalHockeyLeagueHTTP {
	return &NationalHockeyLeagueHTTP{
		service: service,
		logg:    logg,
	}
}

// @Summary Get All NHL Teams
// @Description Get All NHL Teams with all their data
// @Tags NHL
// @Security BearerAuth
// @Produce json
// @Success 200 {object} []model.NHLTeamsOutput
// @Failure 401 {object} httplib.ErrorResponseExample "Unauthorized"
// @Failure 500 {object} httplib.ErrorResponseExample "Internal error"
// @Router /app/nhl/teams [get]
func (h *NationalHockeyLeagueHTTP) GetNHLTeams(w http.ResponseWriter, r *http.Request) {
	teams, err := h.service.GetTeams()
	if err != nil {
		httplib.NewErrorResponse(w, h.logg, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(teams)
}

// @Summary Get NHL Team
// @Description Get only !ONE! NHL Team with all his data
// @Tags NHL
// @Security BearerAuth
// @Produce json
// @Success 200 {object} model.NHLTeamsOutput
// @Failure 400 {object} httplib.ErrorResponseExample "Bad request"
// @Failure 401 {object} httplib.ErrorResponseExample "Unauthorized"
// @Failure 500 {object} httplib.ErrorResponseExample "Internal error"
// @Router /app/nhl/team/{id} [get]
func (h *NationalHockeyLeagueHTTP) GetNHLTeam(w http.ResponseWriter, r *http.Request) {
	idTeam, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httplib.NewErrorResponse(w, h.logg, http.StatusBadRequest, err.Error())
		return
	}

	team, err := h.service.GetTheTeam(idTeam)
	if err != nil {
		httplib.NewErrorResponse(w, h.logg, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(team)
}

// @Summary Get All Players
// @Description Get all players with all their data. Require JWT token
// @Tags NHL
// @Security BearerAuth
// @Produce json
// @Success 200 {object} []model.TeamRosterDBOutput
// @Failure 401 {object} httplib.ErrorResponseExample "Unauthorized"
// @Failure 500 {object} httplib.ErrorResponseExample "Internal error"
// @Router /app/nhl/players [get]
func (h *NationalHockeyLeagueHTTP) GetPlayers(w http.ResponseWriter, r *http.Request) {
	roster, err := h.service.GetAllRoster()
	if err != nil {
		httplib.NewErrorResponse(w, h.logg, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(roster)
}

// @Summary Get Roster By Team's ID
// @Description Get roster by team's ID. Require JWT token
// @Tags NHL
// @Security BearerAuth
// @Produce json
// @Success 200 {object} []model.TeamRosterDBOutput
// @Failure 400 {object} httplib.ErrorResponseExample "Bad request"
// @Failure 401 {object} httplib.ErrorResponseExample "Unauthorized"
// @Failure 500 {object} httplib.ErrorResponseExample "Internal error"
// @Router /app/nhl/team/{id}/roster [get]
func (h *NationalHockeyLeagueHTTP) GetPlayersByTeam(w http.ResponseWriter, r *http.Request) {
	teamID, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httplib.NewErrorResponse(w, h.logg, http.StatusBadRequest, err.Error())
		return
	}

	roster, err := h.service.GetTheRosterByTeam(teamID)
	if err != nil {
		httplib.NewErrorResponse(w, h.logg, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(roster)
}

// @Summary Get NHL Schedule
// @Description get token for account
// @Tags NHL
// @Security BearerAuth
// @Produce json
// @Success 200 {object} []model.NHLScheduleOutput
// @Failure 401 {object} httplib.ErrorResponseExample "Unauthorized"
// @Failure 500 {object} httplib.ErrorResponseExample "Internal error"
// @Router /app/nhl/schedule [get]
func (h *NationalHockeyLeagueHTTP) GetNHLSchedule(w http.ResponseWriter, r *http.Request) {
	schedule, err := h.service.GetSchedule()
	if err != nil {
		httplib.NewErrorResponse(w, h.logg, http.StatusInternalServerError, err.Error())
		//return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(schedule)
}

// @Summary Get Schedule By Team's ID
// @Description Get schedule by team's ID. Require JWT token
// @Tags NHL
// @Security BearerAuth
// @Produce json
// @Success 200 {object} []model.NHLScheduleOutput
// @Failure 400 {object} httplib.ErrorResponseExample "Bad request"
// @Failure 401 {object} httplib.ErrorResponseExample "Unauthorized"
// @Failure 500 {object} httplib.ErrorResponseExample "Internal error"
// @Router /app/nhl/team/{id}/schedule [get]
func (h *NationalHockeyLeagueHTTP) GetScheduleByTeam(w http.ResponseWriter, r *http.Request) {
	teamID, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httplib.NewErrorResponse(w, h.logg, http.StatusBadRequest, err.Error())
		return
	}

	teamSchedule, err := h.service.GetScheduleByTeam(teamID)
	if err != nil {
		httplib.NewErrorResponse(w, h.logg, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(teamSchedule)
}

// @Summary Get Last NHL Schedule
// @Description get token for account
// @Tags NHL
// @Security BearerAuth
// @Produce json
// @Success 200 {object} []model.NHLScheduleOutput
// @Failure 400 {object} httplib.ErrorResponseExample "Bad request"
// @Failure 401 {object} httplib.ErrorResponseExample "Unauthorized"
// @Failure 500 {object} httplib.ErrorResponseExample "Internal error"
// @Router /app/nhl/schedule/last/{id} [get]
func (h *NationalHockeyLeagueHTTP) GetLastNHLSchedule(w http.ResponseWriter, r *http.Request) {
	count, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httplib.NewErrorResponse(w, h.logg, http.StatusBadRequest, err.Error())
		return
	}

	schedule, err := h.service.GetLastSchedule(count)
	if err != nil {
		httplib.NewErrorResponse(w, h.logg, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(schedule)
}
