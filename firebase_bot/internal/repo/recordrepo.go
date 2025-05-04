package repo

import "firebase_bot/internal/data"

type RecordRepo interface {
	SaveOrUpdate(record *data.RecordSave) error
	GetRecord(batchId string) (*data.RecordSave, error)
}
