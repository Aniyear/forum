package main

import (
	db "forum/internal/database"
	"forum/internal/handlers"
	"forum/internal/session"
	"forum/internal/web"
	"log"
	"net/http"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	db.Init("./forum.db")
	web.InitTemplates()

	session.CleanSession()

	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	http.HandleFunc("/", handlers.IndexHandler)
	http.HandleFunc("/register", handlers.Register)
	http.HandleFunc("/login", handlers.Login)
	http.HandleFunc("/logout", handlers.Logout)
	http.HandleFunc("/profile", handlers.AuthRequired(handlers.ProfileHandler))
	http.HandleFunc("/posts/new", handlers.AuthRequired(handlers.NewPost))
	http.HandleFunc("/post/create", handlers.AuthRequired(handlers.CreatePost))
	http.HandleFunc("/comment/create", handlers.AuthRequired(handlers.CreateComment))
	http.HandleFunc("/post/like", handlers.AuthRequired(handlers.LikePost))
	http.HandleFunc("/comment/like", handlers.AuthRequired(handlers.LikeComment))

	log.Println("Server started on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
