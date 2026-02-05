package session

import (
	db "forum/internal/database"
	"github.com/google/uuid"
	"net/http"
)

func CreateSession(userID int, w http.ResponseWriter) error {
	sessionID := uuid.NewString()

	_, err := db.DB.Exec(
		"INSERT INTO sessions (id, user_id) VALUES (?, ?)",
		sessionID,
		userID,
	)

	if err != nil {
		return err
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    sessionID,
		Path:     "/",
		HttpOnly: true,
	})

	return nil
}

func GetUserID(r *http.Request) (int, bool) {
	cookie, err := r.Cookie("session_id")
	if err != nil {
		return 0, false
	}

	var UserID int

	err = db.DB.QueryRow(
		"SELECT user_id FROM sessions WHERE id = ?",
		cookie.Value,
	).Scan(&UserID)

	if err != nil {
		return 0, false
	}

	return UserID, true
}

func DeleteSession(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_id")
	if err == nil {
		db.DB.Exec("DELETE FROM sessions WHERE id = ?", cookie.Value)
	}

	http.SetCookie(w, &http.Cookie{
		Name:   "session_id",
		Value:  "",
		Path:   "/",
		MaxAge: -1})
}
