package model

type MLBTeamsOutput struct {
	ID         int    `json:"id" db:"id"`
	ImgURL     string `json:"img_url" db:"img_url"`
	Abbr       string `json:"abbr" db:"abbreviation"`
	Name       string `json:"name" db:"name"`
	Conference string `json:"conference" db:"conference"`
	Division   string `json:"division" db:"division"`
}
