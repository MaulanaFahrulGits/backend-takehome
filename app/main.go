package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"app/internal/db"
	"app/internal/handler"
	"app/internal/repository"
	"app/internal/usecase"
)

func main() {
	// Initialize database connection
	db.InitDB()
	defer db.DB.Close()

	// Initialize repositories
	userRepo := repository.NewUserRepository(db.DB)
	postRepo := repository.NewPostRepository(db.DB)
	commentRepo := repository.NewCommentRepository(db.DB)

	// Initialize single usecase instance
	uc := usecase.NewUsecase(userRepo, postRepo, commentRepo)

	// Initialize handler layer
	h := handler.NewHandler(uc)

	// Set up handlers/routes
	http.HandleFunc("/register", h.Register)
	http.HandleFunc("/login", h.Login)
	http.HandleFunc("/posts", h.Posts)
	http.HandleFunc("/posts/", h.Posts)

	port := getEnv("PORT", "8080")
	fmt.Printf("Server is running on http://localhost:%s\n", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
