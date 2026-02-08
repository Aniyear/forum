package handlers

import (
	"forum/internal/database"
	"forum/internal/models"
	"forum/internal/web"
	"net/http"
	"strconv"
)

func IndexHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	//posts, err := db.GetAllPosts()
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

	web.Index.ExecuteTemplate(w, "base.html", posts)
}
