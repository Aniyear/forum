package session

import (
	db "forum/internal/database"
	"net/http"
	"time"

	"github.com/google/uuid"
)

const sessionTTL = 24 * time.Hour

func CreateSession(w http.ResponseWriter, r *http.Request, userID int) error {
	if cookie, err := r.Cookie("session_id"); err == nil {
		db.DB.Exec(
			"DELETE FROM sessions WHERE id = ?",
			cookie.Value,
		)
	}

	db.DB.Exec(
		"DELETE FROM sessions WHERE user_id = ?",
		userID,
	)

	sessionID := uuid.New().String()
	expiresAt := time.Now().Add(sessionTTL)

	_, err := db.DB.Exec(`
		INSERT INTO sessions (id, user_id, expires_at)
		VALUES(?,?,?)`, sessionID, userID, expiresAt)
	if err != nil {
		return err
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    sessionID,
		Path:     "/",
		Expires:  expiresAt,
		HttpOnly: true,
	})

	return nil
}

func GetUserID(w http.ResponseWriter, r *http.Request) (int, bool) {
	cookie, err := r.Cookie("session_id")
	if err != nil {
		return 0, false
	}

	var userID int
	var expiresAt time.Time

	err = db.DB.QueryRow(
		"SELECT user_id, expires_at FROM sessions WHERE id = ?",
		cookie.Value,
	).Scan(&userID, &expiresAt)

	if err != nil {
		return 0, false
	}

	if time.Now().After(expiresAt) {
		db.DB.Exec("DELETE FROM sessions WHERE id = ?", cookie.Value)

		http.SetCookie(w, &http.Cookie{
			Name:   "session_id",
			Value:  "",
			Path:   "/",
			MaxAge: -1,
		})
		return 0, false
	}

	newExpiresAt := time.Now().Add(sessionTTL)
	db.DB.Exec("UPDATE sessions SET expires_at = ? WHERE id = ?", newExpiresAt, cookie.Value)

	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    cookie.Value,
		Path:     "/",
		Expires:  newExpiresAt,
		HttpOnly: true,
	})

	return userID, true
}
