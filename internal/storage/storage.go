package storage

import (
	model "github.com/DeMarDeXis/VProj/internal/model"
	"github.com/DeMarDeXis/VProj/internal/storage/postgres"
	teamsStorage "github.com/DeMarDeXis/VProj/internal/storage/postgres/teams"
	"github.com/jmoiron/sqlx"
)

type Authorization interface {
	CreateUser(user model.User) (int, error)
	GetUser(username, password string) (model.User, error)
	// -----------ADMIN ENDPOINTS---------------
	CreateRequestToAdminQueue(id int, admin model.Admin) (int, error)
	GetAllAdminRequests() ([]model.UserAdminData, error)
	//GetAdmin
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

type Storage struct {
	Authorization
	FavouriteList
	NHLList
	NBAList
	NFLList
	MLBList
}

func NewStorage(db *sqlx.DB) *Storage {
	return &Storage{
		Authorization: postgres.NewAuth(db),
		FavouriteList: postgres.NewFavouriteList(db),
		NHLList:       postgres.NewNHLList(db),
		NBAList:       teamsStorage.NewNBAStorage(db),
		NFLList:       teamsStorage.NewNFLStorage(db),
		MLBList:       teamsStorage.NewMLBStorage(db),
	}
}
