package server

import (
	"net/http"

	"contact-manager/internal/repository"
)

// setupRoutes registers all HTTP routes
func setupRoutes(mux *http.ServeMux, repo repository.Repository) {
	// API endpoints with manual routing (stdlib ServeMux is simple)
	mux.HandleFunc("/api/contacts", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			handleListContacts(repo)(w, r)
		case http.MethodPost:
			handleCreateContact(repo)(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// /api/contacts/{id} - needs to distinguish GET/PUT/DELETE
	mux.HandleFunc("/api/contacts/", func(w http.ResponseWriter, r *http.Request) {
		// Only allow if has ID: /api/contacts/123
		if r.URL.Path == "/api/contacts/" || r.URL.Path == "/api/contacts" {
			// No ID - redirect to handler above
			http.Error(w, "ID required", http.StatusBadRequest)
			return
		}

		switch r.Method {
		case http.MethodGet:
			handleGetContact(repo)(w, r)
		case http.MethodPut:
			handleUpdateContact(repo)(w, r)
		case http.MethodDelete:
			handleDeleteContact(repo)(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Serve static files (web/index.html)
	fs := http.FileServer(http.Dir("web"))
	mux.Handle("/", fs)
}
