package mongo

import (
	"github.com/dashfun_web3/common_data"
	"go.mongodb.org/mongo-driver/mongo"
)

type GameRepoImpl struct {
	db *mongo.Database
	c  *mongo.Collection
}

func NewGameRepo() *GameRepoImpl {
	dao := &GameRepoImpl{
		db: GetMongoDatabase(),
	}
	dao.initDB()
	return dao
}

func (g *GameRepoImpl) initDB() {
}

func (g GameRepoImpl) GetGameById(gameId string) (*common_data.DashFunGame, error) {
}

func (g GameRepoImpl) SaveOrUpdate(game *common_data.DashFunGame) (*common_data.DashFunGame, error) {
}

func (g GameRepoImpl) GetGameByName(gameName string) (*common_data.DashFunGame, error) {
}

func (g GameRepoImpl) FindGames(keyword string, genre, flags []int, status common_data.DashFunGameStatus, size, page int64) (games []*common_data.DashFunGame, totalPages int, err error) {
}

func (g GameRepoImpl) FindGameList(listType common_data.GameListType, count int) (games []*common_data.DashFunGame, err error) {
}
