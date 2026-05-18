package handlers

import (
	"fmt"
	"html/template"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"forum/database"
	"forum/models"
	"forum/utils"

	"github.com/google/uuid"
)

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	filter := r.URL.Query().Get("filter")
	category := r.URL.Query().Get("category")

	userID, _ := utils.GetUserIDFromSession(r)

	query := `
	SELECT p.id, p.user_id, p.title, p.content, COALESCE(p.image_path,''), u.username, p.created_at,
	(SELECT COUNT(*) FROM post_likes pl WHERE pl.post_id = p.id AND pl.is_like = 1),
	(SELECT COUNT(*) FROM post_likes pl WHERE pl.post_id = p.id AND pl.is_like = -1)
	FROM posts p
	JOIN users u ON p.user_id = u.id
	`
	args := []interface{}{}

	switch filter {
	case "mine":
		if userID != "" {
			query += ` WHERE p.user_id = ?`
			args = append(args, userID)
		}
	case "liked":
		if userID != "" {
			query += ` JOIN post_likes pl2 ON pl2.post_id = p.id WHERE pl2.user_id = ? AND pl2.is_like = 1`
			args = append(args, userID)
		}
	}

	if category != "" {
		if strings.Contains(query, "WHERE") {
			query += ` AND p.id IN (
				SELECT pc.post_id FROM post_categories pc
				WHERE pc.category_id = ?
			)`
		} else {
			query += ` WHERE p.id IN (
				SELECT pc.post_id FROM post_categories pc
				WHERE pc.category_id = ?
			)`
		}
		args = append(args, category)
	}

	query += ` ORDER BY p.created_at DESC`

	rows, err := database.DB.Query(query, args...)
	if err != nil {
		fmt.Println("Erreur SQL HomeHandler:", err)
		http.Error(w, "Erreur serveur", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var posts []models.Post
	for rows.Next() {
		var p models.Post
		err := rows.Scan(
			&p.ID, &p.UserID, &p.Title, &p.Content, &p.ImagePath,
			&p.Author, &p.CreatedAt, &p.LikeCount, &p.DislikeCount,
		)
		if err != nil {
			fmt.Println("Erreur scan post:", err)
			continue
		}
		p.Categories = getCategoriesByPostID(p.ID)
		posts = append(posts, p)
	}

	categories := getAllCategories()

	data := struct {
		Posts      []models.Post
		Categories []models.Category
		UserID     string
	}{
		Posts:      posts,
		Categories: categories,
		UserID:     userID,
	}

	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		fmt.Println("Erreur parse templates/index.html:", err)
		http.Error(w, "Erreur chargement template", http.StatusInternalServerError)
		return
	}

	if err := tmpl.Execute(w, data); err != nil {
		fmt.Println("Erreur execute templates/index.html:", err)
		http.Error(w, "Erreur affichage page", http.StatusInternalServerError)
		return
	}
}

func CreatePostHandler(w http.ResponseWriter, r *http.Request) {
	userID, err := utils.GetUserIDFromSession(r)
	if err != nil || userID == "" {
		http.Error(w, "Connexion requise", http.StatusUnauthorized)
		return
	}

	if r.Method == http.MethodGet {
		data := struct {
			Categories []models.Category
		}{
			Categories: getAllCategories(),
		}

		tmpl, err := template.ParseFiles("templates/create-post.html")
		if err != nil {
			fmt.Println("Erreur parse templates/create-post.html:", err)
			http.Error(w, "Erreur chargement template", http.StatusInternalServerError)
			return
		}

		if err := tmpl.Execute(w, data); err != nil {
			fmt.Println("Erreur execute templates/create-post.html:", err)
			http.Error(w, "Erreur affichage page", http.StatusInternalServerError)
		}
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}

	title := strings.TrimSpace(r.FormValue("title"))
	content := strings.TrimSpace(r.FormValue("content"))
	categoryIDs := r.Form["categories"]

	if title == "" || content == "" {
		http.Error(w, "Titre et contenu obligatoires", http.StatusBadRequest)
		return
	}

	postID := uuid.New().String()
	imagePath := ""

	file, header, err := r.FormFile("image")
	if err == nil {
		defer file.Close()

		if header.Size > 20*1024*1024 {
			http.Error(w, "Image trop lourde", http.StatusBadRequest)
			return
		}

		ext := strings.ToLower(filepath.Ext(header.Filename))
		if ext != ".jpg" && ext != ".jpeg" && ext != ".png" && ext != ".gif" {
			http.Error(w, "Format d'image non supporté", http.StatusBadRequest)
			return
		}

		if err := os.MkdirAll("static/images", os.ModePerm); err != nil {
			http.Error(w, "Erreur création dossier image", http.StatusInternalServerError)
			return
		}

		filename := postID + ext
		dst, err := os.Create(filepath.Join("static/images", filename))
		if err != nil {
			http.Error(w, "Erreur sauvegarde image", http.StatusInternalServerError)
			return
		}
		defer dst.Close()

		if _, err := io.Copy(dst, file); err != nil {
			http.Error(w, "Erreur copie image", http.StatusInternalServerError)
			return
		}

		imagePath = "/static/images/" + filename
	}

	_, err = database.DB.Exec(
		`INSERT INTO posts (id, user_id, title, content, image_path, created_at)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		postID, userID, title, content, imagePath, time.Now(),
	)
	if err != nil {
		fmt.Println("Erreur insertion post:", err)
		http.Error(w, "Erreur création post", http.StatusInternalServerError)
		return
	}

	for _, catID := range categoryIDs {
		_, err := database.DB.Exec(
			`INSERT INTO post_categories (post_id, category_id) VALUES (?, ?)`,
			postID, catID,
		)
		if err != nil {
			fmt.Println("Erreur insertion post_categories:", err)
		}
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func ViewPostHandler(w http.ResponseWriter, r *http.Request) {
	postID := r.URL.Query().Get("id")
	userID, _ := utils.GetUserIDFromSession(r)

	var post models.Post
	err := database.DB.QueryRow(`
		SELECT p.id, p.user_id, p.title, p.content, COALESCE(p.image_path,''), u.username, p.created_at,
		(SELECT COUNT(*) FROM post_likes pl WHERE pl.post_id = p.id AND pl.is_like = 1),
		(SELECT COUNT(*) FROM post_likes pl WHERE pl.post_id = p.id AND pl.is_like = -1)
		FROM posts p
		JOIN users u ON p.user_id = u.id
		WHERE p.id = ?`, postID).
		Scan(&post.ID, &post.UserID, &post.Title, &post.Content, &post.ImagePath, &post.Author, &post.CreatedAt, &post.LikeCount, &post.DislikeCount)
	if err != nil {
		fmt.Println("Erreur récupération post:", err)
		http.NotFound(w, r)
		return
	}

	post.Categories = getCategoriesByPostID(post.ID)

	rows, err := database.DB.Query(`
		SELECT c.id, c.post_id, c.user_id, u.username, c.content, c.created_at,
		(SELECT COUNT(*) FROM comment_likes cl WHERE cl.comment_id = c.id AND cl.is_like = 1),
		(SELECT COUNT(*) FROM comment_likes cl WHERE cl.comment_id = c.id AND cl.is_like = -1)
		FROM comments c
		JOIN users u ON u.id = c.user_id
		WHERE c.post_id = ?
		ORDER BY c.created_at DESC`, postID)
	if err != nil {
		fmt.Println("Erreur récupération commentaires:", err)
		http.Error(w, "Erreur serveur", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var comments []models.Comment
	for rows.Next() {
		var c models.Comment
		if err := rows.Scan(&c.ID, &c.PostID, &c.UserID, &c.Author, &c.Content, &c.CreatedAt, &c.LikeCount, &c.DislikeCount); err == nil {
			c.CanDelete = userID != "" && c.UserID == userID
			comments = append(comments, c)
		}
	}

	data := struct {
		Post      models.Post
		Comments  []models.Comment
		UserID    string
		CanDelete bool
	}{
		Post:      post,
		Comments:  comments,
		UserID:    userID,
		CanDelete: userID != "" && userID == post.UserID,
	}

	tmpl, err := template.ParseFiles("templates/post.html")
	if err != nil {
		fmt.Println("Erreur parse templates/post.html:", err)
		http.Error(w, "Erreur chargement template", http.StatusInternalServerError)
		return
	}

	if err := tmpl.Execute(w, data); err != nil {
		fmt.Println("Erreur execute templates/post.html:", err)
		http.Error(w, "Erreur affichage page", http.StatusInternalServerError)
		return
	}
}

func getAllCategories() []models.Category {
	rows, err := database.DB.Query(`SELECT id, name FROM categories ORDER BY name`)
	if err != nil {
		fmt.Println("Erreur getAllCategories:", err)
		return nil
	}
	defer rows.Close()

	var categories []models.Category
	for rows.Next() {
		var c models.Category
		if rows.Scan(&c.ID, &c.Name) == nil {
			categories = append(categories, c)
		}
	}
	return categories
}

func getCategoriesByPostID(postID string) []models.Category {
	rows, err := database.DB.Query(`
		SELECT c.id, c.name
		FROM categories c
		JOIN post_categories pc ON pc.category_id = c.id
		WHERE pc.post_id = ?`, postID)
	if err != nil {
		fmt.Println("Erreur getCategoriesByPostID:", err)
		return nil
	}
	defer rows.Close()

	var categories []models.Category
	for rows.Next() {
		var c models.Category
		if rows.Scan(&c.ID, &c.Name) == nil {
			categories = append(categories, c)
		}
	}
	return categories
}
