// Package repository provides data persistence for contacts.
package repository

import (
	"errors"

	"contact-manager/internal/model"
)

// ErrNotFound is returned when a contact is not found.
var ErrNotFound = errors.New("contact not found")

// Repository defines the interface for contact storage.
type Repository interface {
	Save(contact *model.Contact) error
	Update(contact *model.Contact) error
	FindByID(id int) (*model.Contact, error)
	FindAll() ([]*model.Contact, error)
	Search(query string) ([]*model.Contact, error)
	FindFavorites() ([]*model.Contact, error)
	Delete(id int) error
	Count() (int, error)
	Exists(id int) (bool, error)
	Close() error
}
