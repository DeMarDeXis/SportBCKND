package teams

import (
	"github.com/DeMarDeXis/VProj/internal/model"
	"github.com/jmoiron/sqlx"
)

type NFLStorage struct {
	db *sqlx.DB
}

func NewNFLStorage(db *sqlx.DB) *NFLStorage {
	return &NFLStorage{db: db}
}

func (n *NFLStorage) GetTeams() ([]model.NFLTeamsOutput, error) {
	var teams []model.NFLTeamsOutput

	q := `SELECT t.id, t.name, t.abbreviation, t.img_url, n.com_used_abbr, n.division, n.conference
    	FROM teams t 
    	JOIN nfl_teams n
    	ON t.id = n.id_team`

	err := n.db.Select(&teams, q)
	if err != nil {
		return nil, err
	}

	return teams, nil
}
