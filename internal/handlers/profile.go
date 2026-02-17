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
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	userID, valid := session.GetUserID(w, r)
	if !valid {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	user, err := database.GetUserByID(userID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	myPosts, err := database.GetPostsByUserID(userID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	likedPosts, err := database.GetLikedPostsByUserID(userID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	data := ProfileData{
		User:       user,
		MyPosts:    myPosts,
		LikedPosts: likedPosts,
	}

	web.Profile.ExecuteTemplate(w, "base.html", data)
}
