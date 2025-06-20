package postgres

import (
	"fmt"
	"github.com/jmoiron/sqlx"
)

type FavouriteList struct {
	db *sqlx.DB
}

func NewFavouriteList(db *sqlx.DB) *FavouriteList {
	return &FavouriteList{db: db}
}

func (f *FavouriteList) AddTeam(userID int, teamID int) (int, error) {
	tx, err := f.db.Begin()
	if err != nil {
		return 0, fmt.Errorf("error starting transaction: %v", err)
	}
	defer tx.Rollback()

	var id int
	q := `INSERT INTO users_teams(user_id, team_id) VALUES ($1, $2) RETURNING id`
	err = tx.QueryRow(q, userID, teamID).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("error inserting row into users_teams: %v", err)
	}
	if err = tx.Commit(); err != nil {
		return 0, fmt.Errorf("error committing row into users_teams: %v", err)
	}

	return id, nil
}

func (f *FavouriteList) DeleteTeam(userID int, teamID int) (int, error) {
	const op = "internal.storage.postgres.favouriteList.DeleteTeam"

	tx, err := f.db.Begin()
	if err != nil {
		return 0, fmt.Errorf("in the %s \n error starting transaction: %v", op, err)
	}
	defer tx.Rollback()

	var id int

	q := `DELETE FROM users_teams WHERE user_id = $1 AND team_id = $2 RETURNING id`
	err = tx.QueryRow(q, userID, teamID).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("in the %s \n error deleting row into users_teams: %v", op, err)
	}

	if err = tx.Commit(); err != nil {
		return 0, fmt.Errorf("in the %s \n error committing row into users_teams: %v", op, err)
	}

	return id, nil
}
