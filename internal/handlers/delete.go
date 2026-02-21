package handlers

import (
	"forum/internal/database"
	"forum/internal/session"
	"net/http"
	"strconv"
)

func DeletePost(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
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

	post, err := database.GetPostByID(postID)
	if err != nil || post == nil {
		renderError(w, r, http.StatusNotFound, "This post doesn't exist or has been removed.")
		return
	}

	if post.UserID != userID {
		renderError(w, r, http.StatusForbidden, "You can only delete your own posts.")
		return
	}

	err = database.DeletePost(postID)
	if err != nil {
		renderError(w, r, http.StatusInternalServerError, "Could not delete the post. Please try again.")
		return
	}

	if isAJAX(r) {
		jsonResponse(w, map[string]interface{}{"ok": true})
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func DeleteComment(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		renderError(w, r, http.StatusMethodNotAllowed, "This action is not supported.")
		return
	}

	userID, _ := session.GetUserID(w, r)

	err := r.ParseForm()
	if err != nil {
		renderError(w, r, http.StatusBadRequest, "Invalid request. Please try again.")
		return
	}

	commentID, err := strconv.Atoi(r.FormValue("comment_id"))
	if err != nil {
		renderError(w, r, http.StatusBadRequest, "Invalid comment.")
		return
	}

	comment, err := database.GetCommentByID(commentID)
	if err != nil || comment == nil {
		renderError(w, r, http.StatusNotFound, "This comment doesn't exist or has been removed.")
		return
	}

	if comment.UserID != userID {
		renderError(w, r, http.StatusForbidden, "You can only delete your own comments.")
		return
	}

	err = database.DeleteComment(commentID)
	if err != nil {
		renderError(w, r, http.StatusInternalServerError, "Could not delete the comment. Please try again.")
		return
	}

	if isAJAX(r) {
		jsonResponse(w, map[string]interface{}{"ok": true})
		return
	}

	referer := r.Header.Get("Referer")
	if referer == "" {
		referer = "/"
	}
	http.Redirect(w, r, referer, http.StatusSeeOther)
}
