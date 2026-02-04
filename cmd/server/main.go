package main

import (
	"database/sql"
	"html/template"
	"log"
	"net/http"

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

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		indexTmpl.ExecuteTemplate(w, "base.html", nil)
	})

	http.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			loginTmpl.ExecuteTemplate(w, "base.html", nil)
		}

		if r.Method == "POST" {
			err := r.ParseForm()
			if err != nil {
				w.WriteHeader(http.StatusBadRequest)
				w.Write([]byte(err.Error()))
				return
			}

			email := r.FormValue("email")
			password := r.FormValue("password")

			if email == "" || password == "" {
				w.WriteHeader(http.StatusBadRequest)
				w.Write([]byte("email or password is empty"))
				return
			}

			var hashedPassword string

			query := `SELECT password FROM users WHERE email = ?`

			err = db.QueryRow(query, email).Scan(&hashedPassword)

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

			w.Write([]byte("User logged in successfully!"))

			return
		}

		w.WriteHeader(http.StatusMethodNotAllowed)
	})

	http.HandleFunc("/register", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			registerTmpl.ExecuteTemplate(w, "base.html", nil)
		}

		if r.Method == "POST" {
			err := r.ParseForm()
			if err != nil {
				w.WriteHeader(http.StatusBadRequest)
				w.Write([]byte(err.Error()))
				return
			}

			email := r.FormValue("email")
			username := r.FormValue("username")
			password := r.FormValue("password")

			hashedPassword, err := bcrypt.GenerateFromPassword(
				[]byte(password),
				bcrypt.DefaultCost,
			)
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				w.Write([]byte(err.Error()))
				return
			}

			query := `
			INSERT INTO users (email, username, password) VALUES (?,?,?)`

			_, err = db.Exec(query, email, username, string(hashedPassword))
			if err != nil {
				w.WriteHeader(http.StatusBadRequest)
				w.Write([]byte(err.Error()))
				return
			}

			if email == "" || username == "" || password == "" {
				w.WriteHeader(http.StatusBadRequest)
				w.Write([]byte("All fields are required"))
				return
			}

			w.Write([]byte(
				"Email: " + email +
					"\nUsername: " + username +
					"\nPassword: " + string(hashedPassword),
			))

			w.Write([]byte("\nAdded successfully!"))
			return
		}

		w.WriteHeader(http.StatusMethodNotAllowed)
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
	log.Println("Server started on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
