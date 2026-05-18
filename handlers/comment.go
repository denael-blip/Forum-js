package handlers

import (
	"database/sql"
	"log"
	"net/http"
	"strings"
	"time"

	"forum/database"
	"forum/utils"

	"github.com/google/uuid"
)

func CreateCommentHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}

	userID, err := utils.GetUserIDFromSession(r)
	if err != nil || userID == "" {
		http.Error(w, "Vous devez être connecté", http.StatusUnauthorized)
		return
	}

	postID := strings.TrimSpace(r.FormValue("post_id"))
	content := strings.TrimSpace(r.FormValue("content"))

	if postID == "" || content == "" {
		http.Error(w, "Post ou contenu manquant", http.StatusBadRequest)
		return
	}

	var existingPostID string
	err = database.DB.QueryRow("SELECT id FROM posts WHERE id = ?", postID).Scan(&existingPostID)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "Post introuvable", http.StatusNotFound)
			return
		}
		log.Println(err)
		http.Error(w, "Erreur serveur", http.StatusInternalServerError)
		return
	}

	_, err = database.DB.Exec(`
		INSERT INTO comments (id, post_id, user_id, content, created_at)
		VALUES (?, ?, ?, ?, ?)
	`, uuid.New().String(), postID, userID, content, time.Now())
	if err != nil {
		http.Error(w, "Erreur serveur", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/post?id="+postID, http.StatusSeeOther)
}
