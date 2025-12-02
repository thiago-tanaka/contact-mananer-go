package cmd

import (
	"flag"
	"fmt"
	"io"
	"sort"

	"contact-manager/internal/model"
)

// CmdList lists all contacts or only favorites, with optional sorting and limiting.
func CmdList(args []string) error {
	// Create flag set
	fs := flag.NewFlagSet("list", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	// Define flags (local variables)
	var (
		favorites bool
		sortBy    string
		limit     int
	)

	// Register long flags
	fs.BoolVar(&favorites, "favorites", false, "Show only favorites")
	fs.StringVar(&sortBy, "sort", "id", "Sort by: id, name, email, created")
	fs.IntVar(&limit, "limit", 0, "Limit number of results (0 = no limit)")

	// Register short flag aliases
	fs.BoolVar(&favorites, "F", false, "")
	fs.StringVar(&sortBy, "s", "id", "")
	fs.IntVar(&limit, "l", 0, "")

	// Custom usage
	fs.Usage = func() {
		printListUsage()
	}

	// Parse flags
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			fs.Usage()
			return nil
		}
		return err
	}

	// No positional arguments expected
	if fs.NArg() > 0 {
		return fmt.Errorf("list does not accept positional arguments")
	}

	// Get repository
	repo, err := getRepository()
	if err != nil {
		return fmt.Errorf("failed to open repository: %w", err)
	}
	defer repo.Close()

	// Get contacts
	var contacts []*model.Contact
	if favorites {
		contacts, err = repo.FindFavorites()
	} else {
		contacts, err = repo.FindAll()
	}
	if err != nil {
		return fmt.Errorf("failed to get contacts: %w", err)
	}

	// Handle empty results
	if len(contacts) == 0 {
		fmt.Println("No contacts found.")
		return nil
	}

	// Sort contacts
	sortContacts(contacts, sortBy)

	// Apply limit
	if limit > 0 && limit < len(contacts) {
		contacts = contacts[:limit]
	}

	// Print results
	total, err := repo.Count()
	if err != nil {
		// If count fails, just show the filtered count
		total = len(contacts)
	}
	if favorites {
		fmt.Printf("Favorite contacts (%d):\n\n", len(contacts))
	} else {
		fmt.Printf("All contacts (%d total):\n\n", total)
	}

	printTableHeader()
	for _, c := range contacts {
		printContactCompact(c)
	}

	return nil
}

// sortContacts sorts the contact slice by the given field.
// Uses sort.Slice with a custom comparison function.
func sortContacts(contacts []*model.Contact, by string) {
	switch by {
	case "name":
		sort.Slice(contacts, func(i, j int) bool {
			if contacts[i].FirstName == contacts[j].FirstName {
				return contacts[i].LastName < contacts[j].LastName
			}
			return contacts[i].FirstName < contacts[j].FirstName
		})
	case "email":
		sort.Slice(contacts, func(i, j int) bool {
			return contacts[i].Email < contacts[j].Email
		})
	case "created":
		sort.Slice(contacts, func(i, j int) bool {
			return contacts[i].CreatedAt.Before(contacts[j].CreatedAt)
		})
	default: // "id"
		sort.Slice(contacts, func(i, j int) bool {
			return contacts[i].ID < contacts[j].ID
		})
	}
}
