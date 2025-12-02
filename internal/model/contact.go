// Package model defines the data structures used throughout the application.
package model

import (
	"fmt"
	"strings"
	"time"
)

// Contact represents a person's contact information.
type Contact struct {
	ID         int       `json:"id"`
	FirstName  string    `json:"first_name"`
	LastName   string    `json:"last_name"`
	Email      string    `json:"email,omitempty"`
	Phone      string    `json:"phone,omitempty"`
	Address    string    `json:"address,omitempty"`
	Notes      string    `json:"notes,omitempty"`
	IsFavorite bool      `json:"is_favorite"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// FullName returns the contact's full name.
func (c *Contact) FullName() string {
	return fmt.Sprintf("%s %s", c.FirstName, c.LastName)
}

// MatchesQuery checks if contact matches search query (case-insensitive).
func (c *Contact) MatchesQuery(query string) bool {
	query = strings.ToLower(query)

	return strings.Contains(strings.ToLower(c.FirstName), query) ||
		strings.Contains(strings.ToLower(c.LastName), query) ||
		strings.Contains(strings.ToLower(c.Email), query) ||
		strings.Contains(strings.ToLower(c.Phone), query) ||
		strings.Contains(strings.ToLower(c.Address), query) ||
		strings.Contains(strings.ToLower(c.Notes), query)
}

// New creates a new Contact with timestamps initialized.
func New() *Contact {
	now := time.Now()
	return &Contact{
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// NewFull creates a Contact with all fields populated.
func NewFull(firstName, lastName, email, phone, address, notes string, isFavorite bool) *Contact {
	c := New()
	c.FirstName = firstName
	c.LastName = lastName
	c.Email = email
	c.Phone = phone
	c.Address = address
	c.Notes = notes
	c.IsFavorite = isFavorite
	return c
}
