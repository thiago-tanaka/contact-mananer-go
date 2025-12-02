package cmd

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strconv"

	"contact-manager/internal/repository"
)

// CmdShow shows detailed information for a specific contact by ID.
func CmdShow(args []string) error {
	fs := flag.NewFlagSet("show", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	// Custom usage function
	fs.Usage = func() {
		printShowUsage()
	}

	// Parse flags (none for show command, but we still parse for -h/--help)
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			fs.Usage()
			return nil
		}
		return err
	}

	// Validate positional argument
	if fs.NArg() != 1 {
		return fmt.Errorf("show requires exactly one argument: <id>\n\nUsage: contact-manager show <id>")
	}

	// Parse ID from positional argument
	idStr := fs.Arg(0)
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return fmt.Errorf("invalid ID '%s': must be a number", idStr)
	}

	// Get repository using factory (for testability)
	repo, err := getRepository()
	if err != nil {
		return fmt.Errorf("failed to open repository: %w", err)
	}
	defer repo.Close()

	// Find contact by ID
	contact, err := repo.FindByID(id)
	if errors.Is(err, repository.ErrNotFound) {
		return fmt.Errorf("contact with ID %d not found", id)
	}
	if err != nil {
		return fmt.Errorf("failed to get contact: %w", err)
	}

	// Print contact details (uses helper from helpers.go)
	printContact(contact)

	return nil
}
