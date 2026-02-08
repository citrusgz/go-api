package middleware

import (
	"errors"
	"net/http"

	"go-api/api"
	"go-api/internal/tools"
	log "github.com/sirupsen/logrus"
)

var UnAuthorizatedError = errors.New("unauthorized access, invalid username or token.")

func Authorization(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var username string = r.URL.Query().Get("username")
		var token = r.Header.Get("Authorization")

		if username == "" {
			api.RequestErrorHandler(w, UnAuthorizatedError)
			return
		}

		var database *tools.DatabaseInterFace
		var err error
		database, err = tools.NewDataBase()
		if err != nil {
			api.InternalErrorHandler(w)
			return
		}

		var loginDetails *tools.LoginDetails
		loginDetails = (*database).GetUserLoginDetails(username)

		if loginDetails == nil || (token != (*loginDetails).AuthToken) {
			log.Error(UnAuthorizatedError)
			api.RequestErrorHandler(w, UnAuthorizatedError)
			return
		}

		next.ServeHTTP(w, r)

	})
}
