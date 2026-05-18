package database

import (
	"database/sql"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func InitDB() {
	var err error

	DB, err = sql.Open("sqlite3", "./forum.db")
	if err != nil {
		log.Fatal("Erreur ouverture base de données :", err)
	}

	if err = DB.Ping(); err != nil {
		log.Fatal("Erreur connexion base de données :", err)
	}

	createTables()
	seedCategories()
}

func createTables() {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id TEXT PRIMARY KEY,
			username TEXT NOT NULL,
			email TEXT NOT NULL UNIQUE,
			password TEXT NOT NULL
		);`,

		`CREATE TABLE IF NOT EXISTS sessions (
			id TEXT PRIMARY KEY,
			user_id TEXT NOT NULL,
			expires_at DATETIME NOT NULL,
			FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
		);`,

		`CREATE TABLE IF NOT EXISTS categories (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL UNIQUE
		);`,

		`CREATE TABLE IF NOT EXISTS posts (
			id TEXT PRIMARY KEY,
			user_id TEXT NOT NULL,
			title TEXT NOT NULL,
			content TEXT NOT NULL,
			image_path TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
		);`,

		`CREATE TABLE IF NOT EXISTS post_categories (
			post_id TEXT NOT NULL,
			category_id INTEGER NOT NULL,
			PRIMARY KEY (post_id, category_id),
			FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE,
			FOREIGN KEY (category_id) REFERENCES categories(id) ON DELETE CASCADE
		);`,

		`CREATE TABLE IF NOT EXISTS comments (
			id TEXT PRIMARY KEY,
			post_id TEXT NOT NULL,
			user_id TEXT NOT NULL,
			content TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE,
			FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
		);`,

		`CREATE TABLE IF NOT EXISTS post_likes (
			user_id TEXT NOT NULL,
			post_id TEXT NOT NULL,
			is_like INTEGER NOT NULL,
			PRIMARY KEY (user_id, post_id),
			FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
			FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE
		);`,

		`CREATE TABLE IF NOT EXISTS comment_likes (
			user_id TEXT NOT NULL,
			comment_id TEXT NOT NULL,
			is_like INTEGER NOT NULL,
			PRIMARY KEY (user_id, comment_id),
			FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
			FOREIGN KEY (comment_id) REFERENCES comments(id) ON DELETE CASCADE
		);`,
	}

	for _, query := range queries {
		_, err := DB.Exec(query)
		if err != nil {
			log.Fatal("Erreur création tables :", err)
		}
	}
}

func seedCategories() {
	categoryNames := []string{
		"Lore de Runeterra",
		"League of Legends",
		"Champions",
		"Théories & spéculations",
		"Arcane",
		"Demacia",
		"Noxus",
		"Ionia",
		"Freljord",
		"Piltover & Zaun",
		"Bilgewater",
		"Shadow Isles",
		"Shurima",
		"Targon",
		"Ixtal",
		"Bandle City",
		"Void",
	}

	oldToNew := map[string]string{
		"General":  "Lore de Runeterra",
		"Go":       "League of Legends",
		"Security": "Champions",
		"Web":      "Théories & spéculations",
	}

	for oldName, newName := range oldToNew {
		_, err := DB.Exec(`UPDATE categories SET name = ? WHERE name = ?`, newName, oldName)
		if err != nil {
			log.Println("Erreur mise à jour catégorie :", err)
		}
	}

	for _, name := range categoryNames {
		_, err := DB.Exec(`INSERT OR IGNORE INTO categories (name) VALUES (?)`, name)
		if err != nil {
			log.Println("Erreur insertion catégorie :", err)
		}
	}
}
