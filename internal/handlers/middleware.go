package handlers

import (
	"forum/internal/session"
	"net/http"
)

func AuthRequired(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, ok := session.GetUserID(r)
		if !ok {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte("Please login"))
			return
		}
		next(w, r)
	}
}
