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

	err = database.RatePost(postID, userID, value)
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

func LikeComment(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	userID, ok := session.GetUserID(w, r)
	if !ok {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	r.ParseForm()

	commentID, err := strconv.Atoi(r.FormValue("comment_id"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	value, err := strconv.Atoi(r.FormValue("value"))
	if err != nil || (value != 1 && value != -1) {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	err = database.RateComment(commentID, userID, value)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	referer := r.Header.Get("Referer")
	if referer == "" {
		referer = "/"
	}

	http.Redirect(w, r, referer, http.StatusSeeOther)

}
