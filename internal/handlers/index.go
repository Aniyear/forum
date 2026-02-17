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

	if r.URL.Path != "/" {
		renderError(w, r, http.StatusNotFound, "The page you are looking for doesn't exist or has been moved.")
		return
	}

	if r.Method != http.MethodGet {
		renderError(w, r, http.StatusMethodNotAllowed, "This action is not supported.")
		return
	}

	categoryIDstr := r.URL.Query().Get("category")
	var posts []models.Post
	var err error

	if categoryIDstr != "" {
		categoryID, err := strconv.Atoi(categoryIDstr)
		if err != nil {
			renderError(w, r, http.StatusBadRequest, "Invalid category filter.")
			return
		}
		posts, err = database.GetPostsByCategory(categoryID)
	} else {
		posts, err = database.GetAllPosts()
	}
	if err != nil {
		renderError(w, r, http.StatusInternalServerError, "Could not load posts. Please try again later.")
		return
	}

	categories, err := database.GetAllCategories()
	if err != nil {
		renderError(w, r, http.StatusInternalServerError, "Could not load categories. Please try again later.")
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
