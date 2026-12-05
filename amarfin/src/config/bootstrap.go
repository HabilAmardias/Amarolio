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
		return transactioncategories.NewRepository(h)
	}
	tr := func(h db.DBTX) transactioncategories.TransactionRepository {
		return transactions.NewRepository(h)
	}

	tuc := transactions.NewUseCase(handle, tcr)
	truc := transactioncategories.NewUsecase(handle, tr)

	th := transactions.NewHandler(tuc)
	trh := transactioncategories.NewHandler(truc)

	r := &routers.AppRouter{
		App:                        m,
		TransactionHandler:         th,
		TransactionCategoryHandler: trh,
		DB:                         handle,
		Logger:                     lg,
	}
	r.Setup()
}
