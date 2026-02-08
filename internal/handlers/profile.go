package handlers

import (
	"forum/internal/session"
	"net/http"
	"strconv"
)

func ProfileHandler(w http.ResponseWriter, r *http.Request) {
	userID, _ := session.GetUserID(w, r)
	w.Write([]byte("Hello user ID: " + strconv.Itoa(userID)))
}
