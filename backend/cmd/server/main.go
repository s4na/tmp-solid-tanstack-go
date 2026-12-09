package main

import (
	"log"
	"net/http"
	"os"

	"github.com/s4na/tmp-solid-tanstack-go/backend/internal/auth"
	"github.com/s4na/tmp-solid-tanstack-go/backend/internal/comments"
	"github.com/s4na/tmp-solid-tanstack-go/backend/internal/posts"
	"github.com/s4na/tmp-solid-tanstack-go/backend/internal/storage"
)

func main() {
	path := os.Getenv("BLOG_DB_PATH")
	if path == "" {
		path = "blog.db"
	}
	db, err := storage.Open(path)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	postHandler := posts.New(db)
	commentHandler := comments.New(db)
	authManager := auth.New(os.Getenv("BLOG_ADMIN_ID"), os.Getenv("BLOG_ADMIN_PASSWORD"), os.Getenv("BLOG_COOKIE_SECURE") == "true")
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/auth/login", authManager.Login)
	mux.HandleFunc("GET /api/auth/session", authManager.Status)
	mux.HandleFunc("POST /api/auth/logout", authManager.Logout)
	mux.HandleFunc("GET /api/posts", postHandler.List)
	mux.HandleFunc("POST /api/posts", authManager.Require(postHandler.Create))
	mux.HandleFunc("GET /api/posts/{id}", postHandler.Get)
	mux.HandleFunc("GET /api/posts/{id}/comments", commentHandler.List)
	mux.HandleFunc("POST /api/posts/{id}/comments", authManager.Require(commentHandler.Create))
	mux.HandleFunc("PUT /api/posts/{id}", authManager.Require(postHandler.Update))
	mux.HandleFunc("DELETE /api/posts/{id}", authManager.Require(postHandler.Delete))
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	log.Printf("listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
