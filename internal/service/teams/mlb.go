package teams

import (
	"github.com/DeMarDeXis/VProj/internal/model"
	"github.com/DeMarDeXis/VProj/internal/storage"
)

type MLBService struct {
	storage storage.MLBList
}

func NewMLBService(storage storage.MLBList) *MLBService {
	return &MLBService{storage: storage}
}

func (m *MLBService) GetTeams() ([]model.MLBTeamsOutput, error) {
	return m.storage.GetTeams()
}
