package cmd

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strconv"

	"contact-manager/internal/repository"
	"contact-manager/internal/validator"
)

// CmdUpdate updates fields of an existing contact.
// Only explicitly specified fields are updated.
func CmdUpdate(args []string) error {
	// Reorder so flags come before positional args
	args = reorderArgs(args)
	// Create flag set
	fs := flag.NewFlagSet("update", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	// Track which flags were explicitly set
	changed := make(map[string]bool)

	// Define flag variables
	var (
		firstName string
		lastName  string
		email     string
		phone     string
		address   string
		notes     string
		favorite  bool
		clearFav  bool
	)

	// Register flags with change tracking using fs.Func()
	// This pattern allows us to know if a flag was explicitly set
	fs.Func("first-name", "First name", func(s string) error {
		firstName = s
		changed["first-name"] = true
		return nil
	})
	fs.Func("f", "", func(s string) error {
		firstName = s
		changed["first-name"] = true
		return nil
	})

	fs.Func("last-name", "Last name", func(s string) error {
		lastName = s
		changed["last-name"] = true
		return nil
	})
	fs.Func("l", "", func(s string) error {
		lastName = s
		changed["last-name"] = true
		return nil
	})

	fs.Func("email", "Email address", func(s string) error {
		email = s
		changed["email"] = true
		return nil
	})
	fs.Func("e", "", func(s string) error {
		email = s
		changed["email"] = true
		return nil
	})

	fs.Func("phone", "Phone number", func(s string) error {
		phone = s
		changed["phone"] = true
		return nil
	})
	fs.Func("p", "", func(s string) error {
		phone = s
		changed["phone"] = true
		return nil
	})

	fs.Func("address", "Physical address", func(s string) error {
		address = s
		changed["address"] = true
		return nil
	})
	fs.Func("a", "", func(s string) error {
		address = s
		changed["address"] = true
		return nil
	})

	fs.Func("notes", "Additional notes", func(s string) error {
		notes = s
		changed["notes"] = true
		return nil
	})
	fs.Func("n", "", func(s string) error {
		notes = s
		changed["notes"] = true
		return nil
	})

	// Boolean flags work differently - just use BoolVar
	fs.BoolVar(&favorite, "favorite", false, "Mark as favorite")
	fs.BoolVar(&favorite, "F", false, "")
	fs.BoolVar(&clearFav, "clear-favorite", false, "Remove from favorites")

	// Custom usage
	fs.Usage = func() {
		printUpdateUsage()
	}

	// Parse flags
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			fs.Usage()
			return nil
		}
		return err
	}

	// Validate positional argument (ID)
	if fs.NArg() != 1 {
		return fmt.Errorf("update requires exactly one argument: <id>\n\nUsage: contact-manager update <id> [OPTIONS]")
	}

	// Parse ID
	idStr := fs.Arg(0)
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return fmt.Errorf("invalid ID '%s': must be a number", idStr)
	}

	// Get repository
	repo, err := getRepository()
	if err != nil {
		return fmt.Errorf("failed to open repository: %w", err)
	}
	defer repo.Close()

	// Get existing contact
	contact, err := repo.FindByID(id)
	if errors.Is(err, repository.ErrNotFound) {
		return fmt.Errorf("contact with ID %d not found", id)
	}
	if err != nil {
		return fmt.Errorf("failed to get contact: %w", err)
	}

	// Update only changed fields with validation
	if changed["first-name"] {
		if firstName != "" {
			if err := validator.ValidateFirstName(firstName); err != nil {
				return fmt.Errorf("first name: %w", err)
			}
		}
		contact.FirstName = firstName
	}

	if changed["last-name"] {
		if lastName != "" {
			if err := validator.ValidateLastName(lastName); err != nil {
				return fmt.Errorf("last name: %w", err)
			}
		}
		contact.LastName = lastName
	}

	if changed["email"] {
		if email != "" {
			if err := validator.ValidateEmail(email); err != nil {
				return fmt.Errorf("email: %w", err)
			}
		}
		contact.Email = email
	}

	if changed["phone"] {
		if phone != "" {
			if err := validator.ValidatePhone(phone); err != nil {
				return fmt.Errorf("phone: %w", err)
			}
		}
		contact.Phone = phone
	}

	if changed["address"] {
		if address != "" {
			if err := validator.ValidateAddress(address); err != nil {
				return fmt.Errorf("address: %w", err)
			}
		}
		contact.Address = address
	}

	if changed["notes"] {
		if notes != "" {
			if err := validator.ValidateNotes(notes); err != nil {
				return fmt.Errorf("notes: %w", err)
			}
		}
		contact.Notes = notes
	}

	// Handle boolean flags
	if favorite {
		contact.IsFavorite = true
	}
	if clearFav {
		contact.IsFavorite = false
	}

	// Save changes
	if err := repo.Update(contact); err != nil {
		return fmt.Errorf("failed to update contact: %w", err)
	}

	printSuccess("Contact updated (ID: %d)", contact.ID)
	fmt.Println()
	printContact(contact)

	return nil
}
