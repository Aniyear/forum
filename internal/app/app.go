package app

import (
	db "forum/internal/database"
	"forum/internal/handlers"
	"forum/internal/session"
	"forum/internal/web"
	"log"
	"net/http"
)

type App struct {
	mux *http.ServeMux
}

func New() *App {
	db.Init("./forum.db")
	web.InitTemplates()
	session.CleanSession()

	app := &App{
		mux: http.NewServeMux(),
	}

	app.registerRoutes()

	return app
}

func (a *App) registerRoutes() {

	auth := handlers.AuthRequired
	authMsg := handlers.AuthRequiredMsg

	a.mux.Handle("/static/",
		http.StripPrefix("/static/",
			http.FileServer(http.Dir("static")),
		),
	)

	a.mux.HandleFunc("/", handlers.IndexHandler)
	a.mux.HandleFunc("/register", handlers.Register)
	a.mux.HandleFunc("/login", handlers.Login)
	a.mux.HandleFunc("/logout", handlers.Logout)
	a.mux.HandleFunc("/post", handlers.PostPage)

	a.mux.HandleFunc("/profile", auth(handlers.ProfileHandler))
	a.mux.HandleFunc("/posts/new", auth(handlers.NewPost))
	a.mux.HandleFunc("/post/create", auth(handlers.CreatePost))
	a.mux.HandleFunc("/comment/create", authMsg("You need to be logged in to comment.")(handlers.CreateComment))
	a.mux.HandleFunc("/post/like", authMsg("You need to be logged in to like posts.")(handlers.LikePost))
	a.mux.HandleFunc("/comment/like", authMsg("You need to be logged in to like comments.")(handlers.LikeComment))
	a.mux.HandleFunc("/post/delete", auth(handlers.DeletePost))
	a.mux.HandleFunc("/comment/delete", auth(handlers.DeleteComment))
}

func (a *App) Run() {
	log.Println("Server started on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", a.mux))
}
