package handlers

import (
	"encoding/json"
	"forum/internal/database"
	"forum/internal/session"
	"net/http"
	"strconv"
)

func isAJAX(r *http.Request) bool {
	return r.Header.Get("X-Requested-With") == "XMLHttpRequest"
}

func jsonResponse(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func LikePost(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		renderError(w, r, http.StatusMethodNotAllowed, "This action is not supported.")
		return
	}

	userID, _ := session.GetUserID(w, r)

	err := r.ParseForm()
	if err != nil {
		renderError(w, r, http.StatusBadRequest, "Invalid request. Please try again.")
		return
	}

	postID, err := strconv.Atoi(r.FormValue("post_id"))
	if err != nil {
		renderError(w, r, http.StatusBadRequest, "Invalid post.")
		return
	}

	value, err := strconv.Atoi(r.FormValue("value"))
	if err != nil {
		renderError(w, r, http.StatusBadRequest, "Invalid vote value.")
		return
	}

	err = database.RatePost(postID, userID, value)
	if err != nil {
		renderError(w, r, http.StatusBadRequest, "Could not process your vote. Please try again.")
		return
	}

	if isAJAX(r) {
		likes, dislikes, _ := database.GetPostLikes(postID)
		jsonResponse(w, map[string]interface{}{
			"ok":       true,
			"likes":    likes,
			"dislikes": dislikes,
		})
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
		renderError(w, r, http.StatusMethodNotAllowed, "This action is not supported.")
		return
	}

	userID, _ := session.GetUserID(w, r)

	r.ParseForm()

	commentID, err := strconv.Atoi(r.FormValue("comment_id"))
	if err != nil {
		renderError(w, r, http.StatusBadRequest, "Invalid comment.")
		return
	}

	value, err := strconv.Atoi(r.FormValue("value"))
	if err != nil || (value != 1 && value != -1) {
		renderError(w, r, http.StatusBadRequest, "Invalid vote value.")
		return
	}

	err = database.RateComment(commentID, userID, value)
	if err != nil {
		renderError(w, r, http.StatusInternalServerError, "Could not process your vote. Please try again.")
		return
	}

	if isAJAX(r) {
		likes, dislikes, _ := database.GetCommentLikes(commentID)
		jsonResponse(w, map[string]interface{}{
			"ok":       true,
			"likes":    likes,
			"dislikes": dislikes,
		})
		return
	}

	referer := r.Header.Get("Referer")
	if referer == "" {
		referer = "/"
	}
	http.Redirect(w, r, referer, http.StatusSeeOther)
}
