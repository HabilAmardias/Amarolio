package middlewares

import (
	"amarfin/src/constant"
	"amarfin/src/db"
	"amarfin/src/handler"
	"amarfin/src/modules/users"
	"net/http"
	"os"
)

type RegisterUserMiddleware struct {
	db *db.DBHandle
}

func NewRegisterUserMiddleware(db *db.DBHandle) *RegisterUserMiddleware {
	return &RegisterUserMiddleware{db}
}

func (rum *RegisterUserMiddleware) Run(f http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		role := constant.USER_ROLE
		uid, err := handler.GetAuth(r)
		if err != nil {
			r = handler.Error(err, r)
			return
		}

		auid, exist := os.LookupEnv("ADMIN_ID")
		if exist && uid == auid {
			role = constant.ADMIN_ROLE
		}

		ur := users.NewRepository(rum.db)

		if err := ur.RegisterNewUser(r.Context(), uid, role); err != nil {
			r = handler.Error(err, r)
			return
		}

		f.ServeHTTP(w, r)
	})
}
