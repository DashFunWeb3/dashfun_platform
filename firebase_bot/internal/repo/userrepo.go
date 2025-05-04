package repo

import (
	"firebase_bot/internal/data"
)

type UserRepo interface {
	SaveOrUpdate(user *data.User) (*data.User, error)
	GetAllUsers(batchId string) ([]*data.User, error)
}
