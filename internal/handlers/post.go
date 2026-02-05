package handlers

import (
	db "forum/internal/database"
	"forum/internal/session"
	"net/http"
)

func CreatePost(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	userID, ok := session.GetUserID(r)
	if ok != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	err := r.ParseForm()
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(err.Error()))
		return
	}

	title := r.FormValue("title")
	content := r.FormValue("content")
	if title == "" || content == "" {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Title or Content is empty!"))
		return
	}

	query := `INSERT INTO posts (user_id,title, content) VALUES (?, ?, ?)`

	_, err = db.DB.Exec(query, userID, title, content)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(err.Error()))
		return
	}
	w.Write([]byte("Post created successfully!"))
}
