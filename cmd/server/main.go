package main

import (
	"database/sql"
	"html/template"
	"log"
	"net/http"
	"strconv"

	"github.com/google/uuid"
	_ "github.com/mattn/go-sqlite3"
	"golang.org/x/crypto/bcrypt"
)

var db *sql.DB

var indexTmpl = template.Must(template.ParseFiles(
	"../../templates/base.html",
	"../../templates/index.html",
))

var loginTmpl = template.Must(template.ParseFiles(
	"../../templates/base.html",
	"../../templates/login.html",
))

var registerTmpl = template.Must(template.ParseFiles(
	"../../templates/base.html",
	"../../templates/register.html",
))

type PageData struct {
	Page string
}

func GetUserIDFromRequest(r *http.Request) (int, bool) {
	cookie, err := r.Cookie("session_id")
	if err != nil {
		return 0, false
	}

	var UserID int

	err = db.QueryRow(
		"SELECT user_id FROM sessions WHERE id = ?",
		cookie.Value,
	).Scan(&UserID)

	if err != nil {
		return 0, false
	}

	return UserID, true
}

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		indexTmpl.ExecuteTemplate(w, "base.html", nil)
	})

	http.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {

		if r.Method == http.MethodGet {
			loginTmpl.ExecuteTemplate(w, "base.html", nil)
			return
		}

		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		err := r.ParseForm()
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte("Invalid form"))
			return
		}

		email := r.FormValue("email")
		password := r.FormValue("password")

		if email == "" || password == "" {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte("Email and password required"))
			return
		}

		var userID int
		var hashedPassword string

		query := `
		SELECT id, password
		FROM users
		WHERE email = ?
		`

		err = db.QueryRow(query, email).Scan(&userID, &hashedPassword)
		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte("Invalid email or password"))
			return
		}

		err = bcrypt.CompareHashAndPassword(
			[]byte(hashedPassword),
			[]byte(password),
		)
		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte("Invalid email or password"))
			return
		}

		sessionID := uuid.NewString()

		_, err = db.Exec(
			"INSERT INTO sessions (id, user_id) VALUES (?, ?)",
			sessionID,
			userID,
		)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		http.SetCookie(w, &http.Cookie{
			Name:     "session_id",
			Value:    sessionID,
			Path:     "/",
			HttpOnly: true,
		})

		w.Write([]byte("Login successful"))
	})

	http.HandleFunc("/profile", func(w http.ResponseWriter, r *http.Request) {

		userID, ok := GetUserIDFromRequest(r)
		if !ok {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte("Please login"))
			return
		}

		w.Write([]byte("Hello user ID: " + strconv.Itoa(userID)))
	})

	http.HandleFunc("/logout", func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session_id")
		if err == nil {
			db.Exec("DELETE FROM sessions WHERE id = ?", cookie.Value)
		}

		http.SetCookie(w, &http.Cookie{
			Name:   "session_id",
			Value:  "",
			Path:   "/",
			MaxAge: -1})

		w.Write([]byte("Logged out successfully!"))
	})

	http.HandleFunc("/register", func(w http.ResponseWriter, r *http.Request) {

		if r.Method == http.MethodGet {
			registerTmpl.ExecuteTemplate(w, "base.html", nil)
			return
		}

		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		err := r.ParseForm()
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte("Invalid form"))
			return
		}

		email := r.FormValue("email")
		username := r.FormValue("username")
		password := r.FormValue("password")

		if email == "" || username == "" || password == "" {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte("All fields are required"))
			return
		}

		hashedPassword, err := bcrypt.GenerateFromPassword(
			[]byte(password),
			bcrypt.DefaultCost,
		)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte("Server error"))
			return
		}

		query := `
		INSERT INTO users (email, username, password)
		VALUES (?, ?, ?)
		`

		_, err = db.Exec(query, email, username, hashedPassword)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte("User already exists"))
			return
		}

		w.Write([]byte("User registered successfully"))
	})

	var err error
	db, err = sql.Open("sqlite3", "../../internal/database/forum.db")
	if err != nil {
		log.Fatal(err)
	}
	query := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		email TEXT UNIQUE NOT NULL,
		username TEXT UNIQUE NOT NULL,
		password TEXT NOT NULL
	);
	`

	_, err = db.Exec(query)
	if err != nil {
		log.Fatal(err)
	}

	query = `
	CREATE TABLE IF NOT EXISTS sessions (
		id TEXT PRIMARY KEY,
		user_id INTEGER,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	`

	_, err = db.Exec(query)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Server started on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
