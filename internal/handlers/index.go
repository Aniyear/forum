package handlers

import (
	db "forum/internal/database"
	"forum/internal/web"
	"net/http"
)

func IndexHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	posts, err := db.GetAllPosts()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	web.Index.ExecuteTemplate(w, "base.html", posts)
}
