package middlewares

import (
	"amarfin/src/constant"
	"amarfin/src/customerror"
	"amarfin/src/handler"
	"context"
	"net/http"

	"github.com/google/uuid"
)

type AuthenticationMiddleware struct{}

func NewAuthenticationMiddleware() *AuthenticationMiddleware {
	return &AuthenticationMiddleware{}
}

func (am *AuthenticationMiddleware) Run(f http.Handler) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			uid := r.Header.Get(constant.X_USER_ID)
			if err := uuid.Validate(uid); err != nil {
				r = handler.Error(customerror.NewError(
					"invalid credentials",
					err,
					customerror.Unauthenticate,
				), r)
				return
			}
			r = r.WithContext(context.WithValue(r.Context(), constant.AUTH_KEY, uid))
			f.ServeHTTP(w, r)
		},
	)
}
