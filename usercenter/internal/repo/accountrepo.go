package repo

import "github.com/dashfun_web3/common_data"

type AccountRepo interface {
	GetAccountById(accountId string) (*common_data.DashFunAccount, error)
	GetAccountByName(accountName string) (*common_data.DashFunAccount, error)
	SaveOrUpdate(account *common_data.DashFunAccount) (*common_data.DashFunAccount, error)
}
