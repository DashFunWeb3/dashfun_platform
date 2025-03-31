package mongo

import (
	"context"
	"github.com/dashfun_web3/common/config"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"time"
)

var clients map[string]*mongo.Client
var dbs map[string]*mongo.Database

func GetMongoDatabase(mongoCfg config.MongoConfig) *mongo.Database {
	if clients == nil {
		clients = map[string]*mongo.Client{}
	}
	if dbs == nil {
		dbs = map[string]*mongo.Database{}
	}

	key := mongoCfg.Source + "/" + mongoCfg.Database
	client, _ := clients[key]

	if client == nil {
		serverApi := options.ServerAPI(options.ServerAPIVersion1)
		opt := options.Client().ApplyURI(mongoCfg.Source).SetServerAPIOptions(serverApi)
		c, err := mongo.Connect(context.TODO(), opt)

		if err != nil {
			panic(err)
		}

		client = c

		var result bson.M
		db := client.Database(mongoCfg.Database)
		err = db.RunCommand(context.TODO(), bson.D{{"ping", 1}}).Decode(&result)

		if err != nil {
			panic(err)
		}
		clients[key] = client
		dbs[key] = db
	}
	return dbs[key]
}

type IndexInfo struct {
	FieldName string
	Unique    bool
	Sort      int //升序=1，降序=-1
	IndexName string
}

func CreateIndexes(c *mongo.Collection, indexes []IndexInfo) error {
	cursor, err := c.Indexes().List(context.TODO())
	if err != nil {
		return err
	}
	defer cursor.Close(context.TODO())

	isExist := map[string]bool{}

	var index bson.M
	for cursor.Next(context.TODO()) {
		err = cursor.Decode(&index)
		if err != nil {
			return err
		}
		isExist[index["name"].(string)] = true
	}

	var indexModels []mongo.IndexModel

	for _, indexInfo := range indexes {
		if !isExist[indexInfo.IndexName] {
			indexModels = append(indexModels, mongo.IndexModel{
				Keys:    bson.D{{Key: indexInfo.FieldName, Value: indexInfo.Sort}},
				Options: options.Index().SetUnique(indexInfo.Unique).SetName(indexInfo.IndexName),
			})
		}
	}
	if len(indexModels) > 0 {
		_, err = c.Indexes().CreateMany(context.TODO(), indexModels)
		if err != nil {
			return err
		}
	}

	return nil
}

type MongoCursor[T any] struct {
	c      *mongo.Collection
	cursor *mongo.Cursor
}

func (c *MongoCursor[T]) Next(ctx context.Context) bool {
	return c.cursor.Next(ctx)
}

func (c *MongoCursor[T]) Data() (*T, error) {
	var ret T
	err := c.cursor.Decode(&ret)
	if err != nil {
		return nil, err
	}
	return &ret, nil
}

func (c *MongoCursor[T]) Close() {
	c.cursor.Close(context.Background())
}

func newMongoCursor[T any](c *mongo.Collection, filter *bson.D, batchSize int32) (*MongoCursor[T], error) {
	mc := &MongoCursor[T]{
		c: c,
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if filter == nil {
		filter = &bson.D{}
	}
	opt := options.Find().SetBatchSize(batchSize)
	cursor, err := c.Find(ctx, filter, opt)

	if err != nil {
		return nil, err
	}
	mc.cursor = cursor
	return mc, nil
}
