package session

import (
	db "forum/internal/database"
	"time"
)

func CleanSession() {
	go func() {
		ticker := time.NewTicker(10 * time.Minute)
		for range ticker.C {
			db.DB.Exec(
				"DELETE FROM sessions WHERE expires_at < ?",
				time.Now(),
			)
		}
	}()
}
