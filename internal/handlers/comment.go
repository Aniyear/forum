package handlers

import (
	"forum/internal/database"
	"forum/internal/session"
	"net/http"
	"strconv"
	"strings"
)

func CreateComment(w http.ResponseWriter, r *http.Request) {

	if r.Method != "POST" {
		renderError(w, r, http.StatusMethodNotAllowed, "This action is not supported.")
		return
	}

	userID, ok := session.GetUserID(w, r)
	if !ok {
		renderError(w, r, http.StatusUnauthorized, "You need to be logged in to comment.")
		return
	}

	err := r.ParseForm()
	if err != nil {
		renderError(w, r, http.StatusBadRequest, "Invalid form data. Please try again.")
		return
	}

	content := strings.TrimSpace(r.FormValue("content"))
	postIDstr := r.FormValue("post_id")
	postID, err := strconv.Atoi(postIDstr)
	if err != nil {
		renderError(w, r, http.StatusBadRequest, "Invalid post.")
		return
	}

	if content == "" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	_, err = database.DB.Exec(`
	INSERT INTO comments(post_id,user_id, content)
	VALUES (?, ?, ?)
	`, postID, userID, content)
	if err != nil {
		renderError(w, r, http.StatusBadRequest, "Could not add your comment. Please try again.")
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}
