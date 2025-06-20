package model

type NBATeamsOutput struct {
	ID          int     `json:"id" db:"id"`
	ImgURL      string  `json:"img_url" db:"img_url"`
	Abbr        string  `json:"abbr" db:"abbreviation"`
	ComUsedAbbr *string `json:"com_used_abbr" db:"com_used_abbr"`
	Name        string  `json:"name" db:"name"`
	Conference  string  `json:"conference" db:"conference"`
	Division    string  `json:"division" db:"division"`
}
