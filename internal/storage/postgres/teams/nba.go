package teams

import (
	"github.com/DeMarDeXis/VProj/internal/model"
	"github.com/jmoiron/sqlx"
)

type NBAStorage struct {
	db *sqlx.DB
}

func NewNBAStorage(db *sqlx.DB) *NBAStorage {
	return &NBAStorage{db: db}
}

func (n *NBAStorage) GetTeams() ([]model.NBATeamsOutput, error) {
	var teams []model.NBATeamsOutput

	q := `SELECT t.id, t.name, t.abbreviation, t.img_url, n.com_used_abbr, n.division, n.conference
    	FROM teams t 
    	JOIN nba_teams n
    	ON t.id = n.id_team`

	err := n.db.Select(&teams, q)
	if err != nil {
		return nil, err
	}

	return teams, nil
}
