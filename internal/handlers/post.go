package handlers

import (
	"database/sql"
	db "forum/internal/database"
	"forum/internal/models"
	"forum/internal/session"
	"forum/internal/web"
	"net/http"
)

type NewPostData struct {
	Categories []models.Category
	User       *models.User
}

func CreatePost(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	userID, _ := session.GetUserID(w, r)

	err := r.ParseForm()
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(err.Error()))
		return
	}

	title := r.FormValue("title")
	content := r.FormValue("content")
	categories := r.Form["categories"]

	if title == "" || content == "" {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Title or Content is empty!"))
		return
	}

	query := `INSERT INTO posts (user_id,title, content) VALUES (?, ?, ?)`
	var result sql.Result
	result, err = db.DB.Exec(query, userID, title, content)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(err.Error()))
		return
	}

	postID, _ := result.LastInsertId()

	for _, cid := range categories {
		db.DB.Exec(
			"INSERT INTO post_categories (post_id, category_id) VALUES (?, ?)",
			postID,
			cid,
		)
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func NewPost(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	categories, err := db.GetAllCategories()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	var user *models.User
	userID, valid := session.GetUserID(w, r)
	if valid {
		user, _ = db.GetUserByID(userID)
	}

	data := NewPostData{
		Categories: categories,
		User:       user,
	}

	web.NewPost.ExecuteTemplate(w, "base.html", data)
}
