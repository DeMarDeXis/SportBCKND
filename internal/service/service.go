package service

import (
	"github.com/DeMarDeXis/VProj/internal/model"
	teamsService "github.com/DeMarDeXis/VProj/internal/service/teams"
	"github.com/DeMarDeXis/VProj/internal/storage"
)

type Auth interface {
	CreateUser(user model.User) (int, error)
	GenerateToken(username, password string) (string, error)
	ParseToken(accessToken string) (*TokenInfo, error)
	CreateRequestToAdminQueue(userID int, admin model.Admin) (int, error)
	GetAllAdminRequests() ([]model.UserAdminData, error)
}

type FavouriteList interface {
	AddTeam(userID int, teamID int) (int, error)
	DeleteTeam(userID int, teamID int) (int, error)
	GetTeamsByUser(userID int) ([]model.NHLTeamsOutput, error)
}

type NHLList interface {
	GetTeams() ([]model.NHLTeamsOutput, error)
	GetTheTeam(teamID int) (*model.NHLTeamsOutput, error)
	GetTheRosterByTeam(teamID int) (*model.TeamRosterDBOutput, error)
	GetScheduleByTeam(teamID int) ([]model.NHLScheduleOutput, error)
	GetAllRoster() (*[]model.TeamRosterDBOutput, error)
	GetSchedule() ([]model.NHLScheduleOutput, error)
	GetLastSchedule(count int) ([]model.NHLScheduleOutput, error)
}

type NBAList interface {
	GetTeams() ([]model.NBATeamsOutput, error)
}

type NFLList interface {
	GetTeams() ([]model.NFLTeamsOutput, error)
}

type MLBList interface {
	GetTeams() ([]model.MLBTeamsOutput, error)
}

type Service struct {
	Auth
	FavouriteList
	NHLList
	NBAList
	NFLList
	MLBList
}

func NewService(storage *storage.Storage) *Service {
	return &Service{
		Auth:          NewAuthService(storage.Authorization),
		FavouriteList: NewFavouriteListService(storage.FavouriteList),
		NHLList:       NewNHLListService(storage.NHLList),
		NBAList:       teamsService.NewNBAService(storage.NBAList),
		NFLList:       teamsService.NewNFLService(storage.NFLList),
		MLBList:       teamsService.NewMLBService(storage.MLBList),
	}
}
