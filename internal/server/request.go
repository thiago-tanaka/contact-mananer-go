// Package server provides HTTP server functionality for the contact manager.
package server

import (
	"contact-manager/internal/validator"
	"fmt"
)

// CreateContactRequest represents JSON for creating contact
type CreateContactRequest struct {
	FirstName  string `json:"first_name"`
	LastName   string `json:"last_name"`
	Email      string `json:"email,omitempty"`
	Phone      string `json:"phone,omitempty"`
	Address    string `json:"address,omitempty"`
	Notes      string `json:"notes,omitempty"`
	IsFavorite bool   `json:"is_favorite"`
}

// Validate validates request using SAME functions as CLI!
func (r *CreateContactRequest) Validate() error {
	if err := validator.ValidateFirstName(r.FirstName); err != nil {
		return fmt.Errorf("first_name: %w", err)
	}
	if err := validator.ValidateLastName(r.LastName); err != nil {
		return fmt.Errorf("last_name: %w", err)
	}
	if r.Email != "" {
		if err := validator.ValidateEmail(r.Email); err != nil {
			return fmt.Errorf("email: %w", err)
		}
	}
	if r.Phone != "" {
		if err := validator.ValidatePhone(r.Phone); err != nil {
			return fmt.Errorf("phone: %w", err)
		}
	}
	if r.Address != "" {
		if err := validator.ValidateAddress(r.Address); err != nil {
			return fmt.Errorf("address: %w", err)
		}
	}
	if r.Notes != "" {
		if err := validator.ValidateNotes(r.Notes); err != nil {
			return fmt.Errorf("notes: %w", err)
		}
	}
	return nil
}

// UpdateContactRequest allows partial field updates
type UpdateContactRequest struct {
	FirstName  *string `json:"first_name,omitempty"`
	LastName   *string `json:"last_name,omitempty"`
	Email      *string `json:"email,omitempty"`
	Phone      *string `json:"phone,omitempty"`
	Address    *string `json:"address,omitempty"`
	Notes      *string `json:"notes,omitempty"`
	IsFavorite *bool   `json:"is_favorite,omitempty"`
}

// Validate validates only present fields (non-nil pointers)
func (r *UpdateContactRequest) Validate() error {
	if r.FirstName != nil && *r.FirstName != "" {
		if err := validator.ValidateFirstName(*r.FirstName); err != nil {
			return fmt.Errorf("first_name: %w", err)
		}
	}
	if r.LastName != nil && *r.LastName != "" {
		if err := validator.ValidateLastName(*r.LastName); err != nil {
			return fmt.Errorf("last_name: %w", err)
		}
	}
	if r.Email != nil && *r.Email != "" {
		if err := validator.ValidateEmail(*r.Email); err != nil {
			return fmt.Errorf("email: %w", err)
		}
	}
	if r.Phone != nil && *r.Phone != "" {
		if err := validator.ValidatePhone(*r.Phone); err != nil {
			return fmt.Errorf("phone: %w", err)
		}
	}
	if r.Address != nil && *r.Address != "" {
		if err := validator.ValidateAddress(*r.Address); err != nil {
			return fmt.Errorf("address: %w", err)
		}
	}
	if r.Notes != nil && *r.Notes != "" {
		if err := validator.ValidateNotes(*r.Notes); err != nil {
			return fmt.Errorf("notes: %w", err)
		}
	}
	return nil
}

// ErrorResponse represents JSON error
type ErrorResponse struct {
	Error string `json:"error"`
}
