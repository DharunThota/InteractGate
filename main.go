package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gorilla/mux"
	"interactsh-wrapper/processor"
)

func main() {
	// Initialize session manager
	processor.InitSessionManager()

	// Get port from environment or default to 8080
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Create router
	router := mux.NewRouter()
	
	// Apply middleware
	router.Use(processor.LoggingMiddleware)
	router.Use(processor.CORSMiddleware)

	// API routes
	router.HandleFunc("/api/getURL", processor.HandleGetURL).Methods("GET")
	router.HandleFunc("/api/getInteractions", processor.HandleGetInteractions).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/export", processor.HandleExport).Methods("GET")
	router.HandleFunc("/health", processor.HandleHealth).Methods("GET")
	
	// Root route
	router.HandleFunc("/", processor.HandleRoot).Methods("GET")

	// Start server
	log.Printf("Starting Interactsh Wrapper Service on port %s", port)
	log.Printf("Endpoints available:")
	log.Printf("  GET  /api/getURL           - Generate new interactsh URL")
	log.Printf("  POST /api/getInteractions  - Get interactions (with smart filtering)")
	log.Printf("  GET  /api/export           - Export interactions (json/har/curl)")
	log.Printf("  GET  /health               - Health check")
	
	if err := http.ListenAndServe(":"+port, router); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
