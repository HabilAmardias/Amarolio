package middlewares

import (
	"amarfin/src/db"
	"amarfin/src/handler"
	"amarfin/src/modules/rbacs"
	"amarfin/src/modules/users"
	"net/http"
)

type AuthorizationMiddleware struct {
	db        *db.DBHandle
	privilege int
	resource  int
}

func NewAuthorizationMiddleware(db *db.DBHandle, privilege, resource int) *AuthorizationMiddleware {
	return &AuthorizationMiddleware{db, privilege, resource}
}

func (m *AuthorizationMiddleware) Run(f http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		uid, err := handler.GetAuth(r)
		if err != nil {
			r = handler.Error(err, r)
			return
		}
		ur := users.NewRepository(m.db)
		u, err := ur.FindByID(r.Context(), uid)
		if err != nil {
			r = handler.Error(err, r)
			return
		}

		rbacr := rbacs.NewRepository(m.db)
		_, err = rbacr.FindRBAC(r.Context(), u.RoleID, m.privilege, m.resource)
		if err != nil {
			r = handler.Error(err, r)
			return
		}

		f.ServeHTTP(w, r)
	})
}
