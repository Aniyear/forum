package handlers

import (
	"forum/internal/session"
	"net/http"
)

func AuthRequiredMsg(message string) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			_, ok := session.GetUserID(w, r)
			if !ok {
				renderError(w, r, http.StatusUnauthorized, message)
				return
			}
			next(w, r)
		}
	}
}

func AuthRequired(next http.HandlerFunc) http.HandlerFunc {
	return AuthRequiredMsg("You need to be logged in to access this page. Please log in or register.")(next)
}
