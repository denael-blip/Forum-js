package utils

import (
	"database/sql"
	"net/http"
	"time"

	"forum/database"
	"forum/models"
)

func GetUserFromSession(r *http.Request) (*models.User, error) {
	cookie, err := r.Cookie("session")
	if err != nil {
		return nil, err
	}

	sessionID := cookie.Value

	var user models.User
	var expiresAt time.Time

	err = database.DB.QueryRow(`
		SELECT users.id, users.username, users.email, users.role, sessions.expires_at
		FROM sessions
		JOIN users ON sessions.user_id = users.id
		WHERE sessions.id = ?
	`, sessionID).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.Role,
		&expiresAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, err
		}
		return nil, err
	}

	if time.Now().After(expiresAt) {
		_, _ = database.DB.Exec("DELETE FROM sessions WHERE id = ?", sessionID)
		return nil, sql.ErrNoRows
	}

	return &user, nil
}
