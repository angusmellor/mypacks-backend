package main

import (
	"github.com/gorilla/mux"
	"github.com/rs/cors"
	"github.com/yourusername/mypacks/internal/database"
	"github.com/yourusername/mypacks/internal/handlers"
	"github.com/yourusername/mypacks/internal/middleware"
	"log"
	"net/http"
	"os"
)

func main() {
	// Initialize database
	db, err := database.NewDB()
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	// Initialize schema (comment out after first run)
	if os.Getenv("INIT_DB") == "true" {
		if err := db.InitSchema(); err != nil {
			log.Fatal("Failed to initialize schema:", err)
		}
	}

	// Initialize repositories
	userRepo := database.NewUserRepository(db)
	itemRepo := database.NewItemRepository(db)
	packRepo := database.NewPackRepository(db)
	categoryRepo := database.NewCategoryRepository(db)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(userRepo)
	itemHandler := handlers.NewItemHandler(itemRepo)
	packHandler := handlers.NewPackHandler(packRepo)
	categoryHandler := handlers.NewCategoryHandler(categoryRepo)

	// Setup router
	r := mux.NewRouter()

	// Public routes
	r.HandleFunc("/api/auth/register", authHandler.Register).Methods("POST")
	r.HandleFunc("/api/auth/login", authHandler.Login).Methods("POST")
	r.HandleFunc("/api/categories", categoryHandler.GetAll).Methods("GET")

	// Protected routes - wrap with auth middleware
	api := r.PathPrefix("/api").Subrouter()
	api.Use(middleware.AuthMiddleware)

	// Auth routes
	api.HandleFunc("/auth/me", authHandler.Me).Methods("GET")

	// Item routes
	api.HandleFunc("/items", itemHandler.GetAll).Methods("GET")
	api.HandleFunc("/items", itemHandler.Create).Methods("POST")
	api.HandleFunc("/items/{id}", itemHandler.GetByID).Methods("GET")
	api.HandleFunc("/items/{id}", itemHandler.Update).Methods("PUT")
	api.HandleFunc("/items/{id}", itemHandler.Delete).Methods("DELETE")

	// Pack routes
	api.HandleFunc("/packs", packHandler.GetAll).Methods("GET")
	api.HandleFunc("/packs", packHandler.Create).Methods("POST")
	api.HandleFunc("/packs/{id}", packHandler.GetByID).Methods("GET")
	api.HandleFunc("/packs/{id}", packHandler.Update).Methods("PUT")
	api.HandleFunc("/packs/{id}", packHandler.Delete).Methods("DELETE")
	api.HandleFunc("/packs/{id}/items", packHandler.AddItem).Methods("POST")
	api.HandleFunc("/packs/{id}/items/{item_id}", packHandler.RemoveItem).Methods("DELETE")
	api.HandleFunc("/packs/{id}/summary", packHandler.GetSummary).Methods("GET")

	// CORS configuration
	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"http://localhost:3000", "http://localhost:5173"}, // React/Vite dev servers
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
	})

	handler := c.Handler(r)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	if err := http.ListenAndServe(":"+port, handler); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
