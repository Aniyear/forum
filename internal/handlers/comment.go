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

	userID, _ := session.GetUserID(w, r)

	err := r.ParseForm()
	if err != nil {
		if isAJAX(r) {
			w.WriteHeader(http.StatusBadRequest)
			jsonResponse(w, map[string]interface{}{"ok": false, "error": "Invalid form data."})
			return
		}
		renderError(w, r, http.StatusBadRequest, "Invalid form data. Please try again.")
		return
	}

	content := strings.TrimSpace(r.FormValue("content"))
	postIDstr := r.FormValue("post_id")
	postID, err := strconv.Atoi(postIDstr)
	if err != nil {
		if isAJAX(r) {
			w.WriteHeader(http.StatusBadRequest)
			jsonResponse(w, map[string]interface{}{"ok": false, "error": "Invalid post."})
			return
		}
		renderError(w, r, http.StatusBadRequest, "Invalid post.")
		return
	}

	if content == "" {
		if isAJAX(r) {
			w.WriteHeader(http.StatusBadRequest)
			jsonResponse(w, map[string]interface{}{"ok": false, "error": "Comment cannot be empty."})
			return
		}
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	if len([]rune(content)) > 100 {
		if isAJAX(r) {
			w.WriteHeader(http.StatusBadRequest)
			jsonResponse(w, map[string]interface{}{"ok": false, "error": "Comment must be 100 characters or less."})
			return
		}
		renderError(w, r, http.StatusBadRequest, "Comment must be 100 characters or less.")
		return
	}

	result, err := database.DB.Exec(`
	INSERT INTO comments(post_id,user_id, content)
	VALUES (?, ?, ?)
	`, postID, userID, content)
	if err != nil {
		if isAJAX(r) {
			w.WriteHeader(http.StatusInternalServerError)
			jsonResponse(w, map[string]interface{}{"ok": false, "error": "Could not add comment."})
			return
		}
		renderError(w, r, http.StatusBadRequest, "Could not add your comment. Please try again.")
		return
	}

	if isAJAX(r) {
		commentID, _ := result.LastInsertId()
		user, _ := database.GetUserByID(userID)
		username := "Unknown"
		if user != nil {
			username = user.Username
		}
		jsonResponse(w, map[string]interface{}{
			"ok":         true,
			"comment_id": commentID,
			"author":     username,
			"content":    content,
		})
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}
