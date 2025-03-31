package repo

import "github.com/dashfun_web3/common_data"

type GameRepo interface {
	GetGameById(gameId string) (*common_data.DashFunGame, error)
	SaveOrUpdate(game *common_data.DashFunGame) (*common_data.DashFunGame, error)
	GetGameByName(gameName string) (*common_data.DashFunGame, error)
	FindGames(keyword string, genre, flags []int, status common_data.DashFunGameStatus, size, page int64) (games []*common_data.DashFunGame, totalPages int, err error)
	FindGameList(listType common_data.GameListType, count int) (games []*common_data.DashFunGame, err error)
}
