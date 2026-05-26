package handlers

import (
	"log"
	"net/http"

	"forum/database"
	"forum/utils"
)

func LikePostHandler(w http.ResponseWriter, r *http.Request) {
	handlePostReaction(w, r, 1)
}

func DislikePostHandler(w http.ResponseWriter, r *http.Request) {
	handlePostReaction(w, r, -1)
}

func LikeCommentHandler(w http.ResponseWriter, r *http.Request) {
	handleCommentReaction(w, r, 1)
}

func DislikeCommentHandler(w http.ResponseWriter, r *http.Request) {
	handleCommentReaction(w, r, -1)
}

func handlePostReaction(w http.ResponseWriter, r *http.Request, value int) {
	userID, err := utils.GetUserIDFromSession(r)
	if err != nil || userID == "" {
		http.Error(w, "Connexion requise", http.StatusUnauthorized)
		return
	}

	postID := r.FormValue("post_id")
	if postID == "" {
		http.Error(w, "Post introuvable", http.StatusBadRequest)
		return
	}

	_, err = database.DB.Exec(
		`INSERT OR REPLACE INTO post_likes (user_id, post_id, value) VALUES (?, ?, ?)`,
		userID, postID, value,
	)
	if err != nil {
		log.Println("Erreur handlePostReaction:", err)
		http.Error(w, "Erreur serveur", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/post?id="+postID, http.StatusSeeOther)
}

func handleCommentReaction(w http.ResponseWriter, r *http.Request, value int) {
	userID, err := utils.GetUserIDFromSession(r)
	if err != nil || userID == "" {
		http.Error(w, "Connexion requise", http.StatusUnauthorized)
		return
	}

	commentID := r.FormValue("comment_id")
	postID := r.FormValue("post_id")

	if commentID == "" || postID == "" {
		http.Error(w, "Commentaire ou post introuvable", http.StatusBadRequest)
		return
	}

	_, err = database.DB.Exec(
		`INSERT OR REPLACE INTO comment_likes (user_id, comment_id, value) VALUES (?, ?, ?)`,
		userID, commentID, value,
	)
	if err != nil {
		log.Println("Erreur handleCommentReaction:", err)
		http.Error(w, "Erreur serveur", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/post?id="+postID, http.StatusSeeOther)
}
