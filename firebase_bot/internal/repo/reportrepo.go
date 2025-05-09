package repo

import "firebase_bot/internal/data"

type ReportRepo interface {
	SaveOrUpdate(record *data.BotReportData) error
	GetAllRecords() ([]*data.BotReportData, error)
}
