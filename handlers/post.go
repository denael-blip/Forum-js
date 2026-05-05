package handlers

import (
	"html/template"
	"net/http"
	"strings"

	"forum/database"
	"forum/utils"

	uuid "github.com/satori/go.uuid"
)

type Category struct {
	ID   string
	Name string
}

type CreatePostPageData struct {
	Error      string
	Categories []Category
	UserName   string
}

func CreatePostHandler(w http.ResponseWriter, r *http.Request) {
	user, err := utils.GetUserFromSession(r)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	categories, err := getAllCategories()
	if err != nil {
		http.Error(w, "Erreur récupération catégories", http.StatusInternalServerError)
		return
	}

	switch r.Method {
	case http.MethodGet:
		tmpl, err := template.ParseFiles("templates/create_post.html")
		if err != nil {
			http.Error(w, "Erreur chargement page création post", http.StatusInternalServerError)
			return
		}

		data := CreatePostPageData{
			Categories: categories,
			UserName:   user.Username,
		}

		err = tmpl.Execute(w, data)
		if err != nil {
			http.Error(w, "Erreur affichage page création post", http.StatusInternalServerError)
			return
		}

	case http.MethodPost:
		err := r.ParseForm()
		if err != nil {
			http.Error(w, "Erreur formulaire", http.StatusBadRequest)
			return
		}

		title := strings.TrimSpace(r.FormValue("title"))
		content := strings.TrimSpace(r.FormValue("content"))
		selectedCategories := r.Form["categories"]

		if title == "" || content == "" {
			renderCreatePostWithError(w, "Le titre et le contenu sont obligatoires", categories, user.Username)
			return
		}

		if len(selectedCategories) == 0 {
			renderCreatePostWithError(w, "Tu dois sélectionner au moins une catégorie", categories, user.Username)
			return
		}

		postID := uuid.NewV4().String()

		_, err = database.DB.Exec(`
			INSERT INTO posts (id, user_id, title, content)
			VALUES (?, ?, ?, ?)
		`, postID, user.ID, title, content)
		if err != nil {
			http.Error(w, "Erreur insertion post", http.StatusInternalServerError)
			return
		}

		for _, categoryID := range selectedCategories {
			_, err = database.DB.Exec(`
				INSERT INTO post_categories (post_id, category_id)
				VALUES (?, ?)
			`, postID, categoryID)
			if err != nil {
				http.Error(w, "Erreur insertion catégories du post", http.StatusInternalServerError)
				return
			}
		}

		http.Redirect(w, r, "/", http.StatusSeeOther)

	default:
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
	}
}

func getAllCategories() ([]Category, error) {
	rows, err := database.DB.Query(`
		SELECT id, name
		FROM categories
		ORDER BY name ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []Category

	for rows.Next() {
		var category Category
		err := rows.Scan(&category.ID, &category.Name)
		if err != nil {
			return nil, err
		}
		categories = append(categories, category)
	}

	return categories, nil
}

func renderCreatePostWithError(w http.ResponseWriter, message string, categories []Category, username string) {
	tmpl, err := template.ParseFiles("templates/create_post.html")
	if err != nil {
		http.Error(w, "Erreur template", http.StatusInternalServerError)
		return
	}

	data := CreatePostPageData{
		Error:      message,
		Categories: categories,
		UserName:   username,
	}

	err = tmpl.Execute(w, data)
	if err != nil {
		http.Error(w, "Erreur affichage template", http.StatusInternalServerError)
		return
	}
}
