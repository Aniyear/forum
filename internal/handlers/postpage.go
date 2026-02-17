package handlers

import (
	"forum/internal/database"
	"forum/internal/models"
	"forum/internal/session"
	"forum/internal/web"
	"net/http"
	"strconv"
)

type PostPageData struct {
	Post *models.Post
	User *models.User
}

func PostPage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		renderError(w, r, http.StatusMethodNotAllowed, "This action is not supported.")
		return
	}

	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		renderError(w, r, http.StatusBadRequest, "Post ID is required.")
		return
	}

	postID, err := strconv.Atoi(idStr)
	if err != nil {
		renderError(w, r, http.StatusBadRequest, "Invalid post ID.")
		return
	}

	post, err := database.GetPostByID(postID)
	if err != nil {
		renderError(w, r, http.StatusInternalServerError, "Could not load the post. Please try again later.")
		return
	}
	if post == nil {
		renderError(w, r, http.StatusNotFound, "This post doesn't exist or has been removed.")
		return
	}

	var user *models.User
	userID, valid := session.GetUserID(w, r)
	if valid {
		user, _ = database.GetUserByID(userID)
	}

	data := PostPageData{
		Post: post,
		User: user,
	}

	web.PostPage.ExecuteTemplate(w, "base.html", data)
}
