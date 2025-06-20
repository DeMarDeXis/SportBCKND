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
}

type FavouriteList interface {
	AddTeam(userID int, teamID int) (int, error)
	DeleteTeam(userID int, teamID int) (int, error)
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

//It's example/help code:
//func (t *TodoList) GetAll(userID int) ([]model.TodoList, error) {
//	var lists []model.TodoList
//	q := fmt.Sprintf(
//		`SELECT tl.id, tl.title, tl.description, tl.doe_date, tl.created_at, tl.updated_at
//				FROM %s tl
//				INNER JOIN %s ul
//				ON tl.id = ul.list_id
//				WHERE ul.user_id = $1`,
//		todoListsTable, usersListsTable)
//	err := t.db.Select(&lists, q, userID)
//	if err != nil {
//		t.logger.Error("failed to select lists", slog.String("error", err.Error()))
//		return nil, err
//	}
//
//	return lists, nil
//}

//func (t *TodoList) GetByID(userID, listID int) (model.TodoList, error) {
//	var list model.TodoList
//
//	q := fmt.Sprintf(`
//		SELECT tl.id, tl.title, tl.description, tl.doe_date, tl.created_at, tl.updated_at
//		FROM %s tl
//		INNER JOIN %s ul
//		ON tl.id = ul.list_id
//		WHERE ul.user_id = $1
//		AND ul.list_id = $2`,
//		todoListsTable, usersListsTable)
//
//	err := t.db.Get(&list, q, userID, listID)
//	if err != nil {
//		t.logger.Error("failed to get list by id", slog.String("error", err.Error()))
//		return model.TodoList{}, err
//	}
//
//	return list, nil
//}

//func (t *TodoList) Delete(userID, listID int) error {
//	q := fmt.Sprintf("DELETE FROM %s tl USING %s ul WHERE tl.id = ul.list_id AND ul.user_id = $1 AND ul.list_id = $2",
//		todoListsTable, usersListsTable)
//	_, err := t.db.Exec(q, userID, listID)
//	if err != nil {
//		t.logger.Error("failed to delete list", slog.String("error", err.Error()))
//		return err
//	}
//
//	return nil
//}

//func (t *TodoList) Update(userID, listID int, input model.UpdateListInput) error {
//	setValues := make([]string, 0)
//	args := make([]interface{}, 0)
//	argID := 1
//
//	if input.Title != nil {
//		setValues = append(setValues, fmt.Sprintf("title=$%d", argID))
//		args = append(args, *input.Title)
//		argID++
//	}
//
//	if input.Description != nil {
//		setValues = append(setValues, fmt.Sprintf("description=$%d", argID))
//		args = append(args, *input.Description)
//		argID++
//	}
//
//	if input.DoeDate != nil {
//		setValues = append(setValues, fmt.Sprintf("doe_date=$%d", argID))
//		args = append(args, *input.DoeDate)
//		argID++
//	}
//
//	setQuery := strings.Join(setValues, ", ")
//
//	// Добавляем userID и listID в список аргументов
//	args = append(args, listID, userID)
//
//	q := fmt.Sprintf(
//		`UPDATE %s tl
//        SET %s
//        FROM %s ul
//        WHERE tl.id = ul.list_id
//        AND ul.list_id = $%d AND ul.user_id = $%d`,
//		todoListsTable, setQuery, usersListsTable, argID, argID+1)
//
//	t.logger.Debug("Update query", slog.String("query", q))
//	t.logger.Debug("Update args", slog.Any("args", args))
//
//	_, err := t.db.Exec(q, args...)
//	if err != nil {
//		t.logger.Error("failed to update list", slog.String("error", err.Error()))
//		return err
//	}
//
//	return nil
//}
