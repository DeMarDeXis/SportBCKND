package handler

import (
	"github.com/DeMarDeXis/VProj/internal/httpHandler/handler/authorization"
	"github.com/DeMarDeXis/VProj/internal/httpHandler/handler/leagues/nhl"
	mwlogger "github.com/DeMarDeXis/VProj/internal/httpHandler/handler/middleware/logger"
	"github.com/DeMarDeXis/VProj/internal/service"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger"
	"log/slog"
	"net/http"
)

type authHTTPMethods interface {
	SignUp(w http.ResponseWriter, r *http.Request)
	SignIn(w http.ResponseWriter, r *http.Request)
	CreateRequestToAdminQueue(w http.ResponseWriter, r *http.Request)
	GetAllAdminRequests(w http.ResponseWriter, r *http.Request)
}

type nhlHTTPMethods interface {
	GetNHLTeams(w http.ResponseWriter, r *http.Request)
	GetNHLTeam(w http.ResponseWriter, r *http.Request)
	GetPlayersByTeam(w http.ResponseWriter, r *http.Request)
	GetScheduleByTeam(w http.ResponseWriter, r *http.Request)
	GetPlayers(w http.ResponseWriter, r *http.Request)
	GetNHLSchedule(w http.ResponseWriter, r *http.Request)
	GetLastNHLSchedule(w http.ResponseWriter, r *http.Request)
}

type Handler struct {
	authHTTPMethods
	nhlHTTPMethods
	service *service.Service
	logg    *slog.Logger
}

func NewHandler(service *service.Service, logg *slog.Logger) *Handler {
	return &Handler{
		authHTTPMethods: authorization.New(service.Auth, logg),
		nhlHTTPMethods:  nhl.New(service.NHLList, logg),
		service:         service,
		logg:            logg,
	}
}

func (h *Handler) InitRoutes(logg *slog.Logger) chi.Router {
	router := chi.NewRouter()

	router.Use(mwlogger.New(logg))
	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)
	router.Use(middleware.Recoverer)
	router.Use(middleware.URLFormat)

	router.Get("/swagger/*", httpSwagger.Handler(
		httpSwagger.URL("http://localhost:8080/swagger/doc.json"),
	))

	//---------- It's block has been described in the comment-------------
	router.Route("/auth", func(r chi.Router) {
		r.Post("/sign-up", h.authHTTPMethods.SignUp)
		r.Post("/sign-in", h.authHTTPMethods.SignIn)
		r.Route("/admin", func(rAdmin chi.Router) {
			rAdmin.Use(h.userIdentity)
			rAdmin.Post("/c_rqst_admin_queue", h.authHTTPMethods.CreateRequestToAdminQueue) // TODO: describe
			rAdmin.Route("/admin_actions", func(rAdminActions chi.Router) {
				rAdminActions.Use(h.adminIdentity)
				rAdminActions.Get("/get_all_requests", h.authHTTPMethods.GetAllAdminRequests)
			})
		})
	})

	router.Route("/app", func(r chi.Router) {
		r.Use(h.userIdentity)
		// It's block has been described in the comment
		r.Route("/favourite_teams", func(routeFavourite chi.Router) {
			routeFavourite.Post("/add_team/{id}", h.addTeamFavourite)      // TODO: test
			routeFavourite.Delete("/del_team/{id}", h.deleteTeamFavourite) // TODO: test
			routeFavourite.Get("/get_teams", h.getFavouriteTeamsByUser)    // TODO: test
		})
		r.Route("/nhl", func(nhlRout chi.Router) {
			nhlRout.Get("/teams", h.nhlHTTPMethods.GetNHLTeams)
			nhlRout.Get("/team/{id}", h.nhlHTTPMethods.GetNHLTeam)
			nhlRout.Get("/team/{id}/roster", h.nhlHTTPMethods.GetPlayersByTeam)
			nhlRout.Get("/team/{id}/schedule", h.nhlHTTPMethods.GetScheduleByTeam)
			// TODO: NEXT
			//nhlRout.Get("/team/{id}/result", h.getNHLTeam)
			nhlRout.Get("/players", h.nhlHTTPMethods.GetPlayers)
			//r.Get("/players/{id}", h.getPlayer)
			//r.Get("/games", h.getGames)
			//r.Get("/games/{id}", h.getGame)
			//r.Get("/standings", h.getStandings)
			//r.Get("/standings/{id}", h.getStandingsByTeam)
			nhlRout.Get("/schedule", h.nhlHTTPMethods.GetNHLSchedule)
			nhlRout.Get("/schedule/last/{id}", h.nhlHTTPMethods.GetLastNHLSchedule)
			//r.Get("/schedule/{id}", h.getScheduleByTeam)
			//r.Get("/stats", h.getStats)
			//r.Get("/stats/{id}", h.getStatsByPlayer)
		})
		// ------------------------------------------
		r.Route("/nba", func(nbaRout chi.Router) {
			nbaRout.Get("/teams", h.getNBATeams)
			//	//r.Get("/teams/{id}", h.getTeam)
			//	//r.Get("/players", h.getPlayers)
			//	//r.Get("/players/{id}", h.getPlayer)
			//	//r.Get("/games", h.getGames)
			//	//r.Get("/games/{id}", h.getGame)
			//	//r.Get("/standings", h.getStandings)
			//	//r.Get("/standings/{id}", h.getStandingsByTeam)
			//	//r.Get("/schedule", h.getSchedule)
			//	//r.Get("/schedule/{id}", h.getScheduleByTeam)
			//	//r.Get("/stats", h.getStats)
			//	//r.Get("/stats/{id}", h.getStatsByPlayer)
		})

		r.Route("/nfl", func(nflRout chi.Router) {
			nflRout.Get("/teams", h.getNFLTeams)
			//	//r.Get("/teams/{id}", h.getTeam)
			//	//r.Get("/players", h.getPlayers)
			//	//r.Get("/players/{id}", h.getPlayer)
			//	//r.Get("/games", h.getGames)
			//	//r.Get("/games/{id}", h.getGame)
			//	//r.Get("/standings", h.getStandings)
			//	//r.Get("/standings/{id}", h.getStandingsByTeam)
			//	//r.Get("/schedule", h.getSchedule)
			//	//r.Get("/schedule/{id}", h.getScheduleByTeam)
			//	//r.Get("/stats", h.getStats)
			//	//r.Get("/stats/{id}", h.getStatsByPlayer)
		})
		r.Route("/mlb", func(mlbRout chi.Router) {
			mlbRout.Get("/teams", h.getMLBTeams)
		})
		//r.Post("/tasks", h.createList)
		//r.Get("/tasks", h.getAllLists)
		//r.Get("/tasks/{id}", h.getListByID)
		//r.Put("/tasks/{id}", h.updateList)
		//r.Delete("/tasks/{id}", h.deleteList)
	})
	return router
}
