package postgres

import (
	"fmt"
	"github.com/DeMarDeXis/VProj/internal/model"
	"github.com/jmoiron/sqlx"
)

type FavouriteList struct {
	db *sqlx.DB
}

func NewFavouriteList(db *sqlx.DB) *FavouriteList {
	return &FavouriteList{db: db}
}

// AddTeam it's storage method for adding team to favourite list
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

// DeleteTeam it's storage method for deleting team from favourite list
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

// GetTeamsByUser it's storage method for getting teams by user
func (f *FavouriteList) GetTeamsByUser(userID int) ([]model.NHLTeamsOutput, error) {
	const op = "internal.storage.postgres.favouriteList.GetTeamsByUser"

	tx, err := f.db.Beginx()
	if err != nil {
		return nil, fmt.Errorf("in the %s \n error starting transaction: %v", op, err)
	}

	defer tx.Rollback()

	var teams []model.NHLTeamsOutput
	q := `SELECT t.id, t.img_url, t.abbreviation, t.name FROM users_teams ut 
    JOIN teams t
    ON ut.team_id = t.id
    JOIN users u
    ON ut.user_id = u.id
    WHERE u.id = $1`

	err = tx.Select(&teams, q, userID)
	if err != nil {
		return nil, fmt.Errorf("in the %s \n error selecting row from users_teams: %v", op, err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("in the %s \n error committing row into users_teams: %v", op, err)
	}

	return teams, nil
}
