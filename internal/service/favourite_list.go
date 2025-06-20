package service

import "github.com/DeMarDeXis/VProj/internal/storage"

type FavouriteListService struct {
	storage storage.FavouriteList
}

func NewFavouriteListService(storage storage.FavouriteList) *FavouriteListService {
	return &FavouriteListService{
		storage: storage,
	}
}

func (f *FavouriteListService) AddTeam(userID int, teamID int) (int, error) {
	return f.storage.AddTeam(userID, teamID)
}

func (f *FavouriteListService) DeleteTeam(userID int, teamID int) (int, error) {
	return f.storage.DeleteTeam(userID, teamID)
}
