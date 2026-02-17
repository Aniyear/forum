package handlers

import (
	"forum/internal/database"
	"forum/internal/models"
	"forum/internal/session"
	"forum/internal/web"
	"net/http"
	"strconv"
)

type IndexData struct {
	Posts      []models.Post
	Categories []models.Category
	User       *models.User
}

func IndexHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	categoryIDstr := r.URL.Query().Get("category")
	var posts []models.Post
	var err error

	if categoryIDstr != "" {
		categoryID, err := strconv.Atoi(categoryIDstr)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		posts, err = database.GetPostsByCategory(categoryID)
	} else {
		posts, err = database.GetAllPosts()
	}
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	categories, err := database.GetAllCategories()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	var user *models.User
	userID, valid := session.GetUserID(w, r)
	if valid {
		user, _ = database.GetUserByID(userID)
	}

	data := IndexData{
		Posts:      posts,
		Categories: categories,
		User:       user,
	}

	web.Index.ExecuteTemplate(w, "base.html", data)
}
