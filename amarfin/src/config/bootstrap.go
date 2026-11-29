package config

import (
	"amarfin/src/db"
	transactioncategories "amarfin/src/modules/transaction_categories"
	"amarfin/src/modules/transactions"
	"amarfin/src/routers"

	"github.com/gorilla/mux"
	"go.uber.org/zap"
)

func Bootstrap(m *mux.Router, handle *db.DBHandle, lg *zap.SugaredLogger) {
	tcr := func(h db.DBTX) transactions.TransactionCategoryRepository {
		return transactioncategories.NewTransactionCategoryRepository(h)
	}

	tus := transactions.NewTransactionUseCase(handle, tcr)
	th := transactions.NewTransactionHandler(tus)

	r := &routers.AppRouter{
		TransactionHandler: th,
		Logger:             lg,
	}
	r.Setup()
}
