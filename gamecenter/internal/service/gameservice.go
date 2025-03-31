package service

import "github.com/dashfun_web3/gamecenter/internal/repo"

type GameService struct {
	gameRepo *repo.GameRepo
}

func NewGameService(gameRepo *repo.GameRepo) *GameService {
	return &GameService{gameRepo: gameRepo}
}
