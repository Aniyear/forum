package handlers

import (
	db "forum/internal/database"
	"forum/internal/models"
	"forum/internal/session"
	"forum/internal/web"
	"net/http"
)

type ErrorData struct {
	StatusCode int
	Title      string
	Message    string
	User       *models.User
}

var statusTitles = map[int]string{
	400: "Bad Request",
	401: "Unauthorized",
	403: "Forbidden",
	404: "Not Found",
	405: "Method Not Allowed",
	500: "Internal Server Error",
}

func renderError(w http.ResponseWriter, r *http.Request, statusCode int, message string) {
	title, ok := statusTitles[statusCode]
	if !ok {
		title = "Error"
	}

	var user *models.User
	userID, valid := session.GetUserID(w, r)
	if valid {
		user, _ = db.GetUserByID(userID)
	}

	w.WriteHeader(statusCode)

	data := ErrorData{
		StatusCode: statusCode,
		Title:      title,
		Message:    message,
		User:       user,
	}

	web.Error.ExecuteTemplate(w, "base.html", data)
}
