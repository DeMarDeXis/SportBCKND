package teams

import (
	"github.com/DeMarDeXis/VProj/internal/model"
	"github.com/jmoiron/sqlx"
)

type MLBStorage struct {
	db *sqlx.DB
}

func NewMLBStorage(db *sqlx.DB) *MLBStorage {
	return &MLBStorage{db: db}
}

func (m *MLBStorage) GetTeams() ([]model.MLBTeamsOutput, error) {
	var teams []model.MLBTeamsOutput

	q := `SELECT t.id, t.img_url, t.name, t.abbreviation, m.conference, m.division 
    FROM teams t
    JOIN mlb_teams m 
    ON t.id = m.id_team`

	err := m.db.Select(&teams, q)
	if err != nil {
		return nil, err
	}

	return teams, nil
}
