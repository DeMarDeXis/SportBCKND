package teams

import (
	"github.com/DeMarDeXis/VProj/internal/model"
	"github.com/DeMarDeXis/VProj/internal/storage"
)

type NFLService struct {
	storage storage.NFLList
}

func NewNFLService(storage storage.NFLList) *NFLService {
	return &NFLService{storage: storage}
}

func (n *NFLService) GetTeams() ([]model.NFLTeamsOutput, error) {
	return n.storage.GetTeams()
}
