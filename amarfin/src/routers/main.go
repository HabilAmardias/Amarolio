package routers

import (
	"amarfin/src/constant"
	"amarfin/src/db"
	"amarfin/src/middlewares"
	transactioncategories "amarfin/src/modules/transaction_categories"
	"amarfin/src/modules/transactions"
	"net/http"

	"github.com/gorilla/mux"
)

type Logger interface {
	Infoln(args ...interface{})
	Errorln(args ...interface{})
}

type AppRouter struct {
	App                        *mux.Router
	TransactionHandler         *transactions.Handler
	TransactionCategoryHandler *transactioncategories.Handler
	DB                         *db.DBHandle
	Logger                     Logger
}

func (ar *AppRouter) Setup() {
	ar.App.Use(middlewares.NewLoggerMiddleware(ar.Logger).Run)
	ar.App.Use(middlewares.NewErrorMiddleware(ar.Logger).Run)
	ar.SetupPublicRouter()
	ar.SetupPrivateRouter()
}

func (ar *AppRouter) SetupPublicRouter() {}

func (ar *AppRouter) SetupPrivateRouter() {
	v1 := ar.App.PathPrefix("/api/v1").Subrouter()
	v1.Use(middlewares.NewAuthenticationMiddleware().Run)
	v1.Use(middlewares.NewRegisterUserMiddleware(ar.DB).Run)

	v1.Handle("/transactions", middlewares.NewAuthorizationMiddleware(
		ar.DB,
		constant.READ_OWN_PRIVILEGE,
		constant.TRANSACTION_RESOURCE,
	).Run(http.HandlerFunc(ar.TransactionHandler.GetTransactionList))).Methods(http.MethodGet)
	v1.Handle("/transactions/dashboard", middlewares.NewAuthorizationMiddleware(
		ar.DB,
		constant.READ_OWN_PRIVILEGE,
		constant.TRANSACTION_RESOURCE,
	).Run(http.HandlerFunc(ar.TransactionHandler.Dashboard))).Methods(http.MethodPost)
	v1.Handle("/transactions/{id}", middlewares.NewAuthorizationMiddleware(
		ar.DB,
		constant.READ_OWN_PRIVILEGE,
		constant.TRANSACTION_RESOURCE,
	).Run(http.HandlerFunc(ar.TransactionHandler.GetDetail))).Methods(http.MethodGet)
	v1.Handle("/transactions", middlewares.NewAuthorizationMiddleware(
		ar.DB,
		constant.CREATE_PRIVILEGE,
		constant.TRANSACTION_RESOURCE,
	).Run(http.HandlerFunc(ar.TransactionHandler.Create))).Methods(http.MethodPost)
	v1.Handle("/transactions/{id}", middlewares.NewAuthorizationMiddleware(
		ar.DB,
		constant.DELETE_OWN_PRIVILEGE,
		constant.TRANSACTION_RESOURCE,
	).Run(http.HandlerFunc(ar.TransactionHandler.Delete))).Methods(http.MethodDelete)
	v1.Handle("/transactions/{id}", middlewares.NewAuthorizationMiddleware(
		ar.DB,
		constant.UPDATE_OWN_PRIVILEGE,
		constant.TRANSACTION_RESOURCE,
	).Run(http.HandlerFunc(ar.TransactionHandler.Update))).Methods(http.MethodPatch)

	v1.Handle("/categories", middlewares.NewAuthorizationMiddleware(
		ar.DB,
		constant.CREATE_PRIVILEGE,
		constant.TRANSACTION_CATEGORY_RESOURCE,
	).Run(http.HandlerFunc(ar.TransactionCategoryHandler.Create))).Methods(http.MethodPost)
	v1.Handle("/categories/{id}", middlewares.NewAuthorizationMiddleware(
		ar.DB,
		constant.DELETE_ALL_PRIVILEGE,
		constant.TRANSACTION_CATEGORY_RESOURCE,
	).Run(http.HandlerFunc(ar.TransactionCategoryHandler.Delete))).Methods(http.MethodDelete)
	v1.Handle("/categories/{id}", middlewares.NewAuthorizationMiddleware(
		ar.DB,
		constant.UPDATE_ALL_PRIVILEGE,
		constant.TRANSACTION_CATEGORY_RESOURCE,
	).Run(http.HandlerFunc(ar.TransactionCategoryHandler.Update))).Methods(http.MethodPatch)
	v1.Handle("/categories", middlewares.NewAuthorizationMiddleware(
		ar.DB,
		constant.READ_ALL_PRIVILEGE,
		constant.TRANSACTION_CATEGORY_RESOURCE,
	).Run(http.HandlerFunc(ar.TransactionCategoryHandler.GetList))).Methods(http.MethodGet)
}
