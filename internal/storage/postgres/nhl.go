package postgres

import (
	"fmt"
	"github.com/DeMarDeXis/VProj/internal/model"
	"github.com/jmoiron/sqlx"
)

type NHLList struct {
	db *sqlx.DB
}

func NewNHLList(db *sqlx.DB) *NHLList {
	return &NHLList{db: db}
}

// GetTeams take all NHL teams from db
func (n *NHLList) GetTeams() ([]model.NHLTeamsOutput, error) {
	var teams []model.NHLTeamsOutput

	q := `SELECT t.id, t.img_url, t.abbreviation, t.name, n.conference, n.division
      FROM teams t 
      JOIN nhl_teams n ON t.id = n.id_team`

	err := n.db.Select(&teams, q)
	if err != nil {
		return nil, err
	}
	return teams, nil
}

func (n *NHLList) GetTheTeam(teamID int) (*model.NHLTeamsOutput, error) {
	const op = "storage.postgres.nhl.getTheTeam"

	var team model.NHLTeamsOutput

	q := `SELECT t.id, t.img_url, t.abbreviation, t.name, n.conference, n.division
			FROM teams t
			JOIN nhl_teams n ON t.id = n.id_team
			WHERE t.id = $1`
	err := n.db.Get(&team, q, teamID)
	if err != nil {
		return nil, fmt.Errorf("in %s \n error getting team %d: %v", op, teamID, err)
	}

	return &team, nil
}

func (n *NHLList) GetTheRosterByTeam(teamID int) (*model.TeamRosterDBOutput, error) {
	const op = "storage.postgres.nhl.getTheRosterByTeam"

	var team struct {
		ID   int    `db:"id"`
		Name string `db:"name"`
	}
	teamQuery := `SELECT t.id, t.name
    			FROM nhl_teams nt
    			JOIN teams t
    			ON t.id = nt.id_team
    			WHERE nt.id_team= $1`
	err := n.db.Get(&team, teamQuery, teamID)
	if err != nil {
		return nil, fmt.Errorf("in %s \n error getting team roster %d: %v", op, teamID, err)
	}

	var result model.TeamRosterDBOutput
	var roster []model.PlayerInfoOutput
	rosterQuery := `SELECT id, number, name, surname, 
       				position, hand, age, acquired_at as acquired, birth_place as birthplace, role, injured
					FROM nhl_roster nr
					WHERE nr.id_team = $1`

	err = n.db.Select(&roster, rosterQuery, teamID)
	if err != nil {
		return nil, fmt.Errorf("in %s \n error getting roster %d: %v", op, teamID, err)
	}

	result = model.TeamRosterDBOutput{
		ID:       team.ID,
		TeamName: team.Name,
		Players:  roster,
	}

	return &result, nil
}

func (n *NHLList) GetScheduleByTeam(teamID int) ([]model.NHLScheduleOutput, error) {
	const op = "storage.postgres.nhl.getScheduleByTeam"

	var teamSchedule []model.NHLScheduleOutput

	queryScheduleByOrigID := `SELECT
								ns.date_game,
								ns.time_game,
								ns.visitor_score,
								ns.home_score,
								ns.attendance,
								ns.game_duration,
								ns.is_overtime,
								ns.venue,
								ns.notes
								FROM nhl_schedule ns
										 JOIN nhl_teams nt ON (ns.visitor_team_id = nt.id OR ns.home_team_id = nt.id)								
								WHERE nt.id_team = $1
								  AND ns.home_score != 0
								  AND ns.visitor_score != 0;`

	err := n.db.Select(&teamSchedule, queryScheduleByOrigID, teamID)
	if err != nil {
		return nil, fmt.Errorf("in %s \n error getting schedule %d: %v", op, teamID, err)
	}

	return teamSchedule, nil
}

func (n *NHLList) GetAllRoster() (*[]model.TeamRosterDBOutput, error) {
	const op = "storage.postgres.nhl.getAllRoster"

	// 1. Сначала получаем все команды
	var teams []struct {
		ID   int    `db:"id"`
		Name string `db:"name"`
	}
	teamQuery := `SELECT t.id, t.name FROM teams t JOIN nhl_teams nt ON t.id = nt.id_team`
	err := n.db.Select(&teams, teamQuery)
	if err != nil {
		return nil, fmt.Errorf("%s: failed to get teams: %v", op, err)
	}

	// 2. Затем для каждой команды получаем игроков
	var result []model.TeamRosterDBOutput
	for _, team := range teams {
		var players []model.PlayerInfoOutput
		playerQuery := `SELECT 
            id, number, name, surname, position, hand, age, 
            acquired_at as acquired, birth_place as birthplace, 
            role, injured
            FROM nhl_roster WHERE id_team = $1`

		err := n.db.Select(&players, playerQuery, team.ID)
		if err != nil {
			return nil, fmt.Errorf("%s: failed to get players for team %d: %v", op, team.ID, err)
		}

		result = append(result, model.TeamRosterDBOutput{
			ID:       team.ID,
			TeamName: team.Name,
			Players:  players,
		})
	}

	return &result, nil
}

// GetSchedule it's util for admin panel
func (n *NHLList) GetSchedule() ([]model.NHLScheduleOutput, error) {
	var nhlGames []model.NHLScheduleOutput

	q := `SELECT
		ns.date_game,
		ns.time_game,
		vt.name AS visitor_team,
		ht.name AS home_team,
		ns.visitor_score,
		ns.home_score,
		ns.attendance,
		ns.game_duration,
		ns.is_overtime,
		ns.venue,
		ns.notes
		FROM nhl_schedule ns
		JOIN
			nhl_teams nvt ON nvt.id = ns.visitor_team_id
		JOIN
			teams vt ON vt.id = nvt.id_team
		JOIN
			nhl_teams nht ON nht.id = ns.home_team_id
		JOIN
			teams ht ON ht.id = nht.id_team
			ORDER BY ns.date_game DESC`

	err := n.db.Select(&nhlGames, q)
	if err != nil {
		return nil, err
	}

	return nhlGames, nil
}

// GetLastSchedule TODO: refactor it
func (n *NHLList) GetLastSchedule(count int) ([]model.NHLScheduleOutput, error) {
	var nhlGames []model.NHLScheduleOutput

	q := `SELECT
		ns.date_game,
		ns.time_game,
		vt.name AS visitor_team,
		ht.name AS home_team,
		ns.visitor_score,
		ns.home_score,
		ns.attendance,
		ns.game_duration,
		ns.is_overtime,
		ns.venue,
		ns.notes
		FROM nhl_schedule ns
		JOIN
			nhl_teams nvt ON nvt.id = ns.visitor_team_id
		JOIN
			teams vt ON vt.id = nvt.id_team
		JOIN
			nhl_teams nht ON nht.id = ns.home_team_id
		JOIN
			teams ht ON ht.id = nht.id_team
		WHERE
			ns.visitor_score != 0 AND ns.home_score != 0
		ORDER BY ns.date_game DESC
		LIMIT $1`

	err := n.db.Select(&nhlGames, q, count)
	if err != nil {
		return nil, err
	}

	return nhlGames, nil
}

// TODO: realize it
//SELECT
//ns.date_game,
//ns.time_game,
//vt.name AS visitor_team,
//ht.name AS home_team,
//ns.visitor_score,
//ns.home_score,
//ns.attendance,
//ns.game_duration,
//ns.is_overtime,
//ns.venue,
//ns.notes
//FROM nhl_schedule ns
//JOIN
//nhl_teams nvt ON nvt.id = ns.visitor_team_id
//JOIN
//teams vt ON vt.id = nvt.id_team
//JOIN
//nhl_teams nht ON nht.id = ns.home_team_id
//JOIN
//teams ht ON ht.id = nht.id_team
//WHERE
//ns.visitor_score != 0 AND ns.home_score != 0
//ORDER BY ns.date_game DESC
//LIMIT 10
