package handlers

import (
	"database/sql"
	"html/template"
	"net/http"
	"strings"
	"time"

	"forum/database"

	uuid "github.com/satori/go.uuid"
	"golang.org/x/crypto/bcrypt"
)

type RegisterPageData struct {
	Error string
}

type LoginPageData struct {
	Error string
}

func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		tmpl, err := template.ParseFiles("templates/register.html")
		if err != nil {
			http.Error(w, "Erreur chargement page register", http.StatusInternalServerError)
			return
		}

		err = tmpl.Execute(w, nil)
		if err != nil {
			http.Error(w, "Erreur affichage page register", http.StatusInternalServerError)
			return
		}

	case http.MethodPost:
		err := r.ParseForm()
		if err != nil {
			http.Error(w, "Erreur formulaire", http.StatusBadRequest)
			return
		}

		username := strings.TrimSpace(r.FormValue("username"))
		email := strings.TrimSpace(r.FormValue("email"))
		password := strings.TrimSpace(r.FormValue("password"))

		if username == "" || email == "" || password == "" {
			renderRegisterWithError(w, "Tous les champs sont obligatoires")
			return
		}

		if len(password) < 6 {
			renderRegisterWithError(w, "Le mot de passe doit contenir au moins 6 caractères")
			return
		}

		var existingID string
		err = database.DB.QueryRow(
			"SELECT id FROM users WHERE email = ? OR username = ?",
			email, username,
		).Scan(&existingID)

		if err != nil && err != sql.ErrNoRows {
			http.Error(w, "Erreur base de données", http.StatusInternalServerError)
			return
		}

		if err == nil {
			renderRegisterWithError(w, "Email ou nom d'utilisateur déjà utilisé")
			return
		}

		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			http.Error(w, "Erreur hash mot de passe", http.StatusInternalServerError)
			return
		}

		userID := uuid.NewV4().String()

		_, err = database.DB.Exec(`
			INSERT INTO users (id, username, email, password_hash)
			VALUES (?, ?, ?, ?)
		`, userID, username, email, string(hashedPassword))
		if err != nil {
			http.Error(w, "Erreur insertion utilisateur", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/login", http.StatusSeeOther)

	default:
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
	}
}

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		tmpl, err := template.ParseFiles("templates/login.html")
		if err != nil {
			http.Error(w, "Erreur chargement page login", http.StatusInternalServerError)
			return
		}

		err = tmpl.Execute(w, nil)
		if err != nil {
			http.Error(w, "Erreur affichage page login", http.StatusInternalServerError)
			return
		}

	case http.MethodPost:
		err := r.ParseForm()
		if err != nil {
			http.Error(w, "Erreur formulaire", http.StatusBadRequest)
			return
		}

		email := strings.TrimSpace(r.FormValue("email"))
		password := strings.TrimSpace(r.FormValue("password"))

		if email == "" || password == "" {
			renderLoginWithError(w, "Tous les champs sont obligatoires")
			return
		}

		var userID string
		var passwordHash string

		err = database.DB.QueryRow(`
			SELECT id, password_hash
			FROM users
			WHERE email = ?
		`, email).Scan(&userID, &passwordHash)

		if err == sql.ErrNoRows {
			renderLoginWithError(w, "Email ou mot de passe incorrect")
			return
		}

		if err != nil {
			http.Error(w, "Erreur base de données", http.StatusInternalServerError)
			return
		}

		err = bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(password))
		if err != nil {
			renderLoginWithError(w, "Email ou mot de passe incorrect")
			return
		}

		sessionID := uuid.NewV4().String()
		expiresAt := time.Now().Add(24 * time.Hour)

		_, err = database.DB.Exec("DELETE FROM sessions WHERE user_id = ?", userID)
		if err != nil {
			http.Error(w, "Erreur suppression ancienne session", http.StatusInternalServerError)
			return
		}

		_, err = database.DB.Exec(`
			INSERT INTO sessions (id, user_id, expires_at)
			VALUES (?, ?, ?)
		`, sessionID, userID, expiresAt)
		if err != nil {
			http.Error(w, "Erreur création session", http.StatusInternalServerError)
			return
		}

		cookie := &http.Cookie{
			Name:     "session",
			Value:    sessionID,
			Path:     "/",
			Expires:  expiresAt,
			MaxAge:   86400,
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
		}

		http.SetCookie(w, cookie)
		http.Redirect(w, r, "/", http.StatusSeeOther)

	default:
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
	}
}

func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session")
	if err == nil {
		_, _ = database.DB.Exec("DELETE FROM sessions WHERE id = ?", cookie.Value)
	}

	expiredCookie := &http.Cookie{
		Name:     "session",
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}

	http.SetCookie(w, expiredCookie)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func renderRegisterWithError(w http.ResponseWriter, message string) {
	tmpl, err := template.ParseFiles("templates/register.html")
	if err != nil {
		http.Error(w, "Erreur template", http.StatusInternalServerError)
		return
	}

	data := RegisterPageData{
		Error: message,
	}

	err = tmpl.Execute(w, data)
	if err != nil {
		http.Error(w, "Erreur affichage template", http.StatusInternalServerError)
		return
	}
}

func renderLoginWithError(w http.ResponseWriter, message string) {
	tmpl, err := template.ParseFiles("templates/login.html")
	if err != nil {
		http.Error(w, "Erreur template", http.StatusInternalServerError)
		return
	}

	data := LoginPageData{
		Error: message,
	}

	err = tmpl.Execute(w, data)
	if err != nil {
		http.Error(w, "Erreur affichage template", http.StatusInternalServerError)
		return
	}
}
