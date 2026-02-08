package handlers

import (
	"forum/internal/database"
	"forum/internal/session"
	"net/http"
	"strconv"
)

func LikePost(w http.ResponseWriter, r *http.Request) {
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

	postID, err := strconv.Atoi(r.FormValue("post_id"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	value, err := strconv.Atoi(r.FormValue("value"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	_, err = database.DB.Exec(`
	INSERT INTO likes (post_id, user_id, value) 
	VALUES (?, ?, ?)
	ON CONFLICT(user_id, post_id) 
	DO UPDATE SET value = EXCLUDED.value
	`, postID, userID, value)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	referer := r.Header.Get("Referer")
	if referer == "" {
		referer = "/"
	}

	http.Redirect(w, r, referer, http.StatusSeeOther)

}
