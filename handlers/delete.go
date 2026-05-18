package handlers

import (
	"database/sql"
	"net/http"

	"forum/database"
	"forum/utils"
)

func DeletePostHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}

	userID, err := utils.GetUserIDFromSession(r)
	if err != nil || userID == "" {
		http.Error(w, "Non autorisé", http.StatusUnauthorized)
		return
	}

	postID := r.FormValue("post_id")
	var ownerID string
	err = database.DB.QueryRow(`SELECT user_id FROM posts WHERE id = ?`, postID).Scan(&ownerID)
	if err != nil {
		if err == sql.ErrNoRows {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "Erreur serveur", http.StatusInternalServerError)
		return
	}

	if ownerID != userID {
		http.Error(w, "Interdit", http.StatusForbidden)
		return
	}

	_, _ = database.DB.Exec(`DELETE FROM post_categories WHERE post_id = ?`, postID)
	_, _ = database.DB.Exec(`DELETE FROM post_likes WHERE post_id = ?`, postID)
	_, _ = database.DB.Exec(`DELETE FROM comment_likes WHERE comment_id IN (SELECT id FROM comments WHERE post_id = ?)`, postID)
	_, _ = database.DB.Exec(`DELETE FROM comments WHERE post_id = ?`, postID)
	_, _ = database.DB.Exec(`DELETE FROM posts WHERE id = ?`, postID)

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func DeleteCommentHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}

	userID, err := utils.GetUserIDFromSession(r)
	if err != nil || userID == "" {
		http.Error(w, "Non autorisé", http.StatusUnauthorized)
		return
	}

	commentID := r.FormValue("comment_id")
	postID := r.FormValue("post_id")

	var ownerID string
	err = database.DB.QueryRow(`SELECT user_id FROM comments WHERE id = ?`, commentID).Scan(&ownerID)
	if err != nil {
		if err == sql.ErrNoRows {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "Erreur serveur", http.StatusInternalServerError)
		return
	}

	if ownerID != userID {
		http.Error(w, "Interdit", http.StatusForbidden)
		return
	}

	_, _ = database.DB.Exec(`DELETE FROM comment_likes WHERE comment_id = ?`, commentID)
	_, _ = database.DB.Exec(`DELETE FROM comments WHERE id = ?`, commentID)

	http.Redirect(w, r, "/post?id="+postID, http.StatusSeeOther)
}
