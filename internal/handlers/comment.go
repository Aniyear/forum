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
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	userID, ok := session.GetUserID(w, r)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	err := r.ParseForm()
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	content := strings.TrimSpace(r.FormValue("content"))
	postIDstr := r.FormValue("post_id")
	postID, err := strconv.Atoi(postIDstr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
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
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}
