package handlers

import (
	"database/sql"
	db "forum/internal/database"
	"forum/internal/models"
	"forum/internal/session"
	"forum/internal/web"
	"net/http"
	"strings"
)

type NewPostData struct {
	Categories         []models.Category
	User               *models.User
	Error              string
	Title              string
	Content            string
	SelectedCategories []string
}

// renderNewPostForm is a helper that loads categories, user, and renders the form.
func renderNewPostForm(w http.ResponseWriter, r *http.Request, errMsg, title, content string, selectedCats []string) {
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
		Categories:         categories,
		User:               user,
		Error:              errMsg,
		Title:              title,
		Content:            content,
		SelectedCategories: selectedCats,
	}

	web.NewPost.ExecuteTemplate(w, "base.html", data)
}

func CreatePost(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		renderError(w, r, http.StatusMethodNotAllowed, "This action is not supported.")
		return
	}

	userID, _ := session.GetUserID(w, r)

	err := r.ParseForm()
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		renderNewPostForm(w, r, "Invalid form data. Please try again.", "", "", nil)
		return
	}

	title := strings.TrimSpace(r.FormValue("title"))
	content := strings.TrimSpace(r.FormValue("content"))
	categories := r.Form["categories"]

	if title == "" && content == "" {
		w.WriteHeader(http.StatusBadRequest)
		renderNewPostForm(w, r, "Please fill in both the title and content.", title, content, categories)
		return
	}
	if title == "" {
		w.WriteHeader(http.StatusBadRequest)
		renderNewPostForm(w, r, "Please enter a title for your post.", title, content, categories)
		return
	}
	if content == "" {
		w.WriteHeader(http.StatusBadRequest)
		renderNewPostForm(w, r, "Please enter the content for your post.", title, content, categories)
		return
	}

	if len([]rune(title)) > 50 {
		w.WriteHeader(http.StatusBadRequest)
		renderNewPostForm(w, r, "Title must be 50 characters or less.", title, content, categories)
		return
	}
	if len([]rune(content)) > 500 {
		w.WriteHeader(http.StatusBadRequest)
		renderNewPostForm(w, r, "Content must be 500 characters or less.", title, content, categories)
		return
	}

	query := `INSERT INTO posts (user_id,title, content) VALUES (?, ?, ?)`
	var result sql.Result
	result, err = db.DB.Exec(query, userID, title, content)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		renderNewPostForm(w, r, "Something went wrong while creating your post. Please try again.", title, content, categories)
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
		renderError(w, r, http.StatusMethodNotAllowed, "This action is not supported.")
		return
	}

	renderNewPostForm(w, r, "", "", "", nil)
}
