package handlers

import (
	"forum/internal/database"
	"forum/internal/models"
	"forum/internal/session"
	"forum/internal/web"
	"net/http"
)

type ProfileData struct {
	User       *models.User
	MyPosts    []models.Post
	LikedPosts []models.Post
}

func ProfileHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		renderError(w, r, http.StatusMethodNotAllowed, "This action is not supported.")
		return
	}

	userID, valid := session.GetUserID(w, r)
	if !valid {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	user, err := database.GetUserByID(userID)
	if err != nil {
		renderError(w, r, http.StatusInternalServerError, "Could not load your profile. Please try again later.")
		return
	}

	myPosts, err := database.GetPostsByUserID(userID)
	if err != nil {
		renderError(w, r, http.StatusInternalServerError, "Could not load your posts. Please try again later.")
		return
	}

	likedPosts, err := database.GetLikedPostsByUserID(userID)
	if err != nil {
		renderError(w, r, http.StatusInternalServerError, "Could not load liked posts. Please try again later.")
		return
	}

	data := ProfileData{
		User:       user,
		MyPosts:    myPosts,
		LikedPosts: likedPosts,
	}

	web.Profile.ExecuteTemplate(w, "base.html", data)
}
