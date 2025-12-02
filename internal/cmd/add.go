package cmd

import (
	"contact-manager/internal/model"
	"contact-manager/internal/validator"
	"flag"
	"fmt"
	"io"
)

// CmdAdd adds a new contact to the database.
func CmdAdd(args []string) error {
	fs := flag.NewFlagSet("add", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	// Define flags as local variables (not package-level!)
	var (
		firstName string
		lastName  string
		email     string
		phone     string
		address   string
		notes     string
		favorite  bool
	)

	// Register long flags
	fs.StringVar(&firstName, "first-name", "", "First name (required)")
	fs.StringVar(&lastName, "last-name", "", "Last name (required)")
	fs.StringVar(&email, "email", "", "Email address")
	fs.StringVar(&phone, "phone", "", "Phone number")
	fs.StringVar(&address, "address", "", "Physical address")
	fs.StringVar(&notes, "notes", "", "Additional notes")
	fs.BoolVar(&favorite, "favorite", false, "Mark as favorite")

	// Register short flag aliases (point to same variables)
	fs.StringVar(&firstName, "f", "", "")
	fs.StringVar(&lastName, "l", "", "")
	fs.StringVar(&email, "e", "", "")
	fs.StringVar(&phone, "p", "", "")
	fs.StringVar(&address, "a", "", "")
	fs.StringVar(&notes, "n", "", "")
	fs.BoolVar(&favorite, "F", false, "")

	// Custom usage function
	fs.Usage = func() {
		printAddUsage()
	}

	// Parse flags
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			fs.Usage()
			return nil
		}
		return err
	}

	// Check for unexpected positional arguments
	if fs.NArg() > 0 {
		return fmt.Errorf("add does not accept positional arguments, only flags")
	}

	// Validate required fields
	if firstName == "" {
		return fmt.Errorf("--first-name is required")
	}
	if lastName == "" {
		return fmt.Errorf("--last-name is required")
	}

	// Validate field formats
	if err := validator.ValidateFirstName(firstName); err != nil {
		return fmt.Errorf("first name: %w", err)
	}
	if err := validator.ValidateLastName(lastName); err != nil {
		return fmt.Errorf("last name: %w", err)
	}
	if email != "" {
		if err := validator.ValidateEmail(email); err != nil {
			return fmt.Errorf("email: %w", err)
		}
	}
	if phone != "" {
		if err := validator.ValidatePhone(phone); err != nil {
			return fmt.Errorf("phone: %w", err)
		}
	}
	if address != "" {
		if err := validator.ValidateAddress(address); err != nil {
			return fmt.Errorf("address: %w", err)
		}
	}
	if notes != "" {
		if err := validator.ValidateNotes(notes); err != nil {
			return fmt.Errorf("notes: %w", err)
		}
	}

	// Get repository
	repo, err := getRepository()
	if err != nil {
		return fmt.Errorf("failed to open repository: %w", err)
	}
	defer repo.Close()

	// Create contact
	contact := model.NewFull(
		firstName,
		lastName,
		email,
		phone,
		address,
		notes,
		favorite,
	)

	// Save to database
	if err := repo.Save(contact); err != nil {
		return fmt.Errorf("failed to save contact: %w", err)
	}

	// Print success message
	printSuccess("Contact added (ID: %d)", contact.ID)
	fmt.Println()
	printContact(contact)

	return nil
}
