package processor

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"interactsh-wrapper/models"
)

var sessionManager *SessionManager

// InitSessionManager initializes the global session manager
func InitSessionManager() {
	sessionManager = NewSessionManager()
}

// HandleGetURL generates a new interactsh URL
func HandleGetURL(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	
	sess, err := sessionManager.CreateSession()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	response := models.GetURLResponse{
		SessionID: sess.ID,
		URL:       sess.URL,
		Message:   "Session created successfully. Use this URL for testing.",
	}

	respondWithJSON(w, http.StatusOK, response)
}

// HandleGetInteractions retrieves interactions for a given URL
func HandleGetInteractions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req models.GetInteractionsRequest
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.URL == "" {
		respondWithError(w, http.StatusBadRequest, "URL is required")
		return
	}

	sess, err := sessionManager.GetSessionByURL(req.URL)
	if err != nil {
		respondWithError(w, http.StatusNotFound, err.Error())
		return
	}

	// Get interactions with optional timestamp and smart filtering
	interactions := sess.GetInteractions()
	sessionCreatedAt := sess.GetCreatedAt()

	// Apply all filters
	filteredInteractions := ApplyFilters(interactions, req.StartTime, req.EndTime, req.Filters, sessionCreatedAt)

	response := models.GetInteractionsResponse{
		URL:          req.URL,
		Count:        len(filteredInteractions),
		Interactions: filteredInteractions,
	}

	respondWithJSON(w, http.StatusOK, response)
}

// HandleExport exports interactions in various formats
func HandleExport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	url := r.URL.Query().Get("url")
	format := r.URL.Query().Get("format")

	if url == "" {
		respondWithError(w, http.StatusBadRequest, "URL parameter is required")
		return
	}

	if format == "" {
		format = "json" // default format
	}

	sess, err := sessionManager.GetSessionByURL(url)
	if err != nil {
		respondWithError(w, http.StatusNotFound, err.Error())
		return
	}

	interactions := sess.GetInteractions()

	switch strings.ToLower(format) {
	case "har":
		ExportAsHAR(w, url, interactions)
	case "curl":
		ExportAsCurl(w, url, interactions)
	case "json":
		respondWithJSON(w, http.StatusOK, map[string]interface{}{
			"url":          url,
			"count":        len(interactions),
			"interactions": interactions,
			"exported_at":  time.Now(),
		})
	default:
		respondWithError(w, http.StatusBadRequest, "Invalid format. Supported: json, har, curl")
	}
}

// HandleHealth returns service health status
func HandleHealth(w http.ResponseWriter, r *http.Request) {
	response := map[string]interface{}{
		"status":          "healthy",
		"active_sessions": sessionManager.GetActiveSessionCount(),
		"timestamp":       time.Now(),
	}
	respondWithJSON(w, http.StatusOK, response)
}

// HandleRoot returns service information
func HandleRoot(w http.ResponseWriter, r *http.Request) {
	response := map[string]interface{}{
		"service": "Interactsh Wrapper Service",
		"version": "1.0.0",
		"endpoints": map[string]string{
			"GET /api/getURL":             "Get a new interactsh URL for testing",
			"POST /api/getInteractions":   "Get interactions for a given URL (supports smart filtering)",
			"GET /api/export":             "Export interactions (formats: json, har, curl)",
			"GET /health":                 "Health check endpoint",
		},
		"features": []string{
			"Smart filtering by protocol, IP, and timing",
			"Export to HAR, curl commands, or JSON",
			"Multi-user session management",
			"Automatic session cleanup",
		},
	}
	respondWithJSON(w, http.StatusOK, response)
}

// respondWithJSON sends a JSON response
func respondWithJSON(w http.ResponseWriter, statusCode int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(payload)
}

// respondWithError sends an error response
func respondWithError(w http.ResponseWriter, statusCode int, message string) {
	respondWithJSON(w, statusCode, models.ErrorResponse{Error: message})
}