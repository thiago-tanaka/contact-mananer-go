package cmd

import (
	"flag"
	"fmt"
	"io"
)

// CmdSearch searches for contacts matching the query (case-insensitive).
func CmdSearch(args []string) error {
	fs := flag.NewFlagSet("search", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	// Custom usage function
	fs.Usage = func() {
		printSearchUsage()
	}

	// Parse flags (none for search, but handles -h/--help)
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			fs.Usage()
			return nil
		}
		return err
	}

	// Validate positional argument
	if fs.NArg() != 1 {
		return fmt.Errorf("search requires exactly one argument: <query>\n\nUsage: contact-manager search <query>")
	}

	// Get search query from positional argument
	query := fs.Arg(0)

	// Get repository
	repo, err := getRepository()
	if err != nil {
		return fmt.Errorf("failed to open repository: %w", err)
	}
	defer repo.Close()

	// Execute search
	contacts, err := repo.Search(query)
	if err != nil {
		return fmt.Errorf("failed to search: %w", err)
	}

	// Display results
	if len(contacts) == 0 {
		fmt.Printf("No contacts found matching '%s'.\n", query)
		return nil
	}

	fmt.Printf("Found %d match(es) for '%s':\n\n", len(contacts), query)
	printTableHeader()
	for _, c := range contacts {
		printContactCompact(c)
	}

	return nil
}
