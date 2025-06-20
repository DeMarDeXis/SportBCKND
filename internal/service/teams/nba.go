package teams

import (
	"github.com/DeMarDeXis/VProj/internal/model"
	"github.com/DeMarDeXis/VProj/internal/storage"
)

type NBAService struct {
	storage storage.NBAList
}

func NewNBAService(storage storage.NBAList) *NBAService {
	return &NBAService{storage: storage}
}

func (n *NBAService) GetTeams() ([]model.NBATeamsOutput, error) {
	return n.storage.GetTeams()
}
