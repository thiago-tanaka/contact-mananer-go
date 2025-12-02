package server

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"contact-manager/internal/model"
	"contact-manager/internal/repository"
)

// handleListContacts returns list of contacts (GET /api/contacts)
func handleListContacts(repo repository.Repository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Fetch from database (REUSES repository!)
		contacts, err := repo.FindAll()
		if err != nil {
			log.Printf("Error fetching contacts: %v", err)
			respondError(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		// Ensure it returns [] instead of null when empty
		if contacts == nil {
			contacts = []*model.Contact{}
		}

		respondJSON(w, contacts, http.StatusOK)
	}
}

// handleGetContact returns contact by ID (GET /api/contacts/{id})
func handleGetContact(repo repository.Repository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Extract ID from path: /api/contacts/123
		id, err := extractID(r.URL.Path)
		if err != nil {
			respondError(w, err.Error(), http.StatusBadRequest)
			return
		}

		// Fetch from database (REUSES repository!)
		contact, err := repo.FindByID(id)
		if errors.Is(err, repository.ErrNotFound) {
			respondError(w, "Contact not found", http.StatusNotFound)
			return
		}
		if err != nil {
			log.Printf("Error fetching contact %d: %v", id, err)
			respondError(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		respondJSON(w, contact, http.StatusOK)
	}
}

// handleCreateContact creates new contact (POST /api/contacts)
func handleCreateContact(repo repository.Repository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Decode JSON from body
		var req CreateContactRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			respondError(w, "Invalid JSON: "+err.Error(), http.StatusBadRequest)
			return
		}

		// Validate (REUSES CLI validator!)
		if err := req.Validate(); err != nil {
			respondError(w, "Validation error: "+err.Error(), http.StatusBadRequest)
			return
		}

		// Create model
		contact := model.NewFull(
			req.FirstName,
			req.LastName,
			req.Email,
			req.Phone,
			req.Address,
			req.Notes,
			req.IsFavorite,
		)

		// Save (REUSES repository!)
		if err := repo.Save(contact); err != nil {
			log.Printf("Error saving contact: %v", err)
			respondError(w, "Failed to save contact", http.StatusInternalServerError)
			return
		}

		respondJSON(w, contact, http.StatusCreated) // 201 Created
	}
}

// handleUpdateContact updates contact (PUT /api/contacts/{id})
func handleUpdateContact(repo repository.Repository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Extract ID
		id, err := extractID(r.URL.Path)
		if err != nil {
			respondError(w, err.Error(), http.StatusBadRequest)
			return
		}

		// Fetch existing contact
		contact, err := repo.FindByID(id)
		if errors.Is(err, repository.ErrNotFound) {
			respondError(w, "Contact not found", http.StatusNotFound)
			return
		}
		if err != nil {
			log.Printf("Error fetching contact: %v", err)
			respondError(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		// Decode JSON
		var req UpdateContactRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			respondError(w, "Invalid JSON: "+err.Error(), http.StatusBadRequest)
			return
		}

		// Validate (REUSES validator!)
		if err := req.Validate(); err != nil {
			respondError(w, "Validation error: "+err.Error(), http.StatusBadRequest)
			return
		}

		// Update only present fields (same logic as CLI update!)
		if req.FirstName != nil {
			contact.FirstName = *req.FirstName
		}
		if req.LastName != nil {
			contact.LastName = *req.LastName
		}
		if req.Email != nil {
			contact.Email = *req.Email
		}
		if req.Phone != nil {
			contact.Phone = *req.Phone
		}
		if req.Address != nil {
			contact.Address = *req.Address
		}
		if req.Notes != nil {
			contact.Notes = *req.Notes
		}
		if req.IsFavorite != nil {
			contact.IsFavorite = *req.IsFavorite
		}

		// Update timestamp
		contact.UpdatedAt = time.Now()

		// Save (REUSES repository!)
		if err := repo.Update(contact); err != nil {
			log.Printf("Error updating contact: %v", err)
			respondError(w, "Failed to update contact", http.StatusInternalServerError)
			return
		}

		respondJSON(w, contact, http.StatusOK)
	}
}

// handleDeleteContact deletes contact (DELETE /api/contacts/{id})
func handleDeleteContact(repo repository.Repository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Extract ID
		id, err := extractID(r.URL.Path)
		if err != nil {
			respondError(w, err.Error(), http.StatusBadRequest)
			return
		}

		// Check if exists
		exists, err := repo.Exists(id)
		if err != nil {
			log.Printf("Error checking existence: %v", err)
			respondError(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		if !exists {
			respondError(w, "Contact not found", http.StatusNotFound)
			return
		}

		// Delete (REUSES repository!)
		if err := repo.Delete(id); err != nil {
			log.Printf("Error deleting contact: %v", err)
			respondError(w, "Failed to delete contact", http.StatusInternalServerError)
			return
		}

		// 204 No Content (sucesso sem body)
		w.WriteHeader(http.StatusNoContent)
	}
}

// --- Helpers ---

// extractID extracts numeric ID from path /api/contacts/123
func extractID(path string) (int, error) {
	// Remove trailing slash
	path = strings.TrimSuffix(path, "/")

	// Split: /api/contacts/123 → ["", "api", "contacts", "123"]
	parts := strings.Split(path, "/")
	if len(parts) < 4 {
		return 0, errors.New("invalid path")
	}

	idStr := parts[len(parts)-1] // last segment
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return 0, errors.New("invalid ID: must be a number")
	}

	return id, nil
}

// respondJSON sends JSON response
func respondJSON(w http.ResponseWriter, data interface{}, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Error encoding JSON: %v", err)
	}
}

// respondError sends JSON error
func respondError(w http.ResponseWriter, message string, status int) {
	respondJSON(w, ErrorResponse{Error: message}, status)
}
