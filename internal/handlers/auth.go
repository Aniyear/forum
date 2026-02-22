package handlers

import (
	db "forum/internal/database"
	"forum/internal/session"
	"forum/internal/web"
	"net/http"
	"unicode"

	"golang.org/x/crypto/bcrypt"
)

func validatePassword(password string) string {
	if len(password) < 8 {
		return "Password must be at least 8 characters long."
	}
	var hasUpper, hasLower, hasNumber bool
	for _, c := range password {
		if unicode.IsUpper(c) {
			hasUpper = true
		}
		if unicode.IsLower(c) {
			hasLower = true
		}
		if unicode.IsNumber(c) {
			hasNumber = true
		}
	}
	if !hasUpper {
		return "Password must contain at least one uppercase letter."
	}
	if !hasLower {
		return "Password must contain at least one lowercase letter."
	}
	if !hasNumber {
		return "Password must contain at least one number."
	}
	return ""
}

func Register(w http.ResponseWriter, r *http.Request) {

	if r.Method == http.MethodGet {
		web.Register.ExecuteTemplate(w, "base.html", map[string]interface{}{})
		return
	}

	if r.Method != http.MethodPost {
		renderError(w, r, http.StatusMethodNotAllowed, "This action is not supported.")
		return
	}

	err := r.ParseForm()
	if err != nil {
		renderError(w, r, http.StatusBadRequest, "Invalid form data. Please try again.")
		return
	}

	email := r.FormValue("email")
	username := r.FormValue("username")
	password := r.FormValue("password")

	if email == "" || username == "" || password == "" {
		renderError(w, r, http.StatusBadRequest, "All fields are required. Please fill in email, username, and password.")
		return
	}

	if pwdError := validatePassword(password); pwdError != "" {
		renderError(w, r, http.StatusBadRequest, pwdError)
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		renderError(w, r, http.StatusInternalServerError, "Something went wrong on our end. Please try again later.")
		return
	}

	query := `
		INSERT INTO users (email, username, password)
		VALUES (?, ?, ?)
		`

	result, err := db.DB.Exec(query, email, username, hashedPassword)
	if err != nil {
		renderError(w, r, http.StatusBadRequest, "A user with this email or username already exists.")
		return
	}

	userID64, err := result.LastInsertId()
	if err != nil {
		renderError(w, r, http.StatusInternalServerError, "Something went wrong on our end. Please try again later.")
		return
	}
	userID := int(userID64)

	err = session.CreateSession(w, r, userID)
	if err != nil {
		renderError(w, r, http.StatusInternalServerError, "Could not create your session. Please try logging in.")
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func Login(w http.ResponseWriter, r *http.Request) {

	if r.Method == http.MethodGet {
		web.Login.ExecuteTemplate(w, "base.html", map[string]interface{}{})
		return
	}

	if r.Method != http.MethodPost {
		renderError(w, r, http.StatusMethodNotAllowed, "This action is not supported.")
		return
	}

	err := r.ParseForm()
	if err != nil {
		renderError(w, r, http.StatusBadRequest, "Invalid form data. Please try again.")
		return
	}

	identifier := r.FormValue("identifier")
	password := r.FormValue("password")

	if identifier == "" || password == "" {
		renderError(w, r, http.StatusBadRequest, "Please provide your email/username and password.")
		return
	}

	var userID int
	var hashedPassword string

	query := `
		SELECT id, password
		FROM users
		WHERE email = ? OR username = ?
		`

	err = db.DB.QueryRow(query, identifier, identifier).Scan(&userID, &hashedPassword)
	if err != nil {
		renderError(w, r, http.StatusUnauthorized, "Invalid email/username or password. Please try again.")
		return
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(hashedPassword),
		[]byte(password),
	)
	if err != nil {
		renderError(w, r, http.StatusUnauthorized, "Invalid email or password. Please try again.")
		return
	}

	err = session.CreateSession(w, r, userID)
	if err != nil {
		renderError(w, r, http.StatusInternalServerError, "Could not create your session. Please try again.")
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func Logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_id")
	if err == nil {
		db.DB.Exec("DELETE FROM sessions WHERE id = ?", cookie.Value)
	}

	http.SetCookie(w, &http.Cookie{
		Name:   "session_id",
		Value:  "",
		Path:   "/",
		MaxAge: -1,
	})

	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
