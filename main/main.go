package main

import (
	"log"
	"net/http"

	"forum/database"
	"forum/handlers"
)

func main() {
	database.InitDB()

	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	http.HandleFunc("/", handlers.HomeHandler)
	http.HandleFunc("/register", handlers.RegisterHandler)
	http.HandleFunc("/login", handlers.LoginHandler)
	http.HandleFunc("/logout", handlers.LogoutHandler)

	http.HandleFunc("/create-post", handlers.CreatePostHandler)
	http.HandleFunc("/post", handlers.ViewPostHandler)
	http.HandleFunc("/comment", handlers.CreateCommentHandler)

	http.HandleFunc("/delete-post", handlers.DeletePostHandler)
	http.HandleFunc("/delete-comment", handlers.DeleteCommentHandler)

	http.HandleFunc("/like-post", handlers.LikePostHandler)
	http.HandleFunc("/dislike-post", handlers.DislikePostHandler)
	http.HandleFunc("/like-comment", handlers.LikeCommentHandler)
	http.HandleFunc("/dislike-comment", handlers.DislikeCommentHandler)

	log.Println("Serveur lancé sur http://127.0.0.1:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
