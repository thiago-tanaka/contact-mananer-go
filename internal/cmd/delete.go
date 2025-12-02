package cmd

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"contact-manager/internal/repository"
)

// CmdDelete deletes a contact after confirmation (unless --force is used).
func CmdDelete(args []string) error {
	args = reorderArgs(args)
	fs := flag.NewFlagSet("delete", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	// Define flags
	var force bool

	// Register flags (long and short)
	fs.BoolVar(&force, "force", false, "Skip confirmation")
	fs.BoolVar(&force, "y", false, "")

	// Custom usage
	fs.Usage = func() {
		printDeleteUsage()
	}

	// Parse flags
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			fs.Usage()
			return nil
		}
		return err
	}

	// Validate positional argument
	if fs.NArg() != 1 {
		return fmt.Errorf("delete requires exactly one argument: <id>\n\nUsage: contact-manager delete <id>")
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

	// Get contact to show before deleting
	contact, err := repo.FindByID(id)
	if errors.Is(err, repository.ErrNotFound) {
		return fmt.Errorf("contact with ID %d not found", id)
	}
	if err != nil {
		return fmt.Errorf("failed to get contact: %w", err)
	}

	// Show contact details
	printContact(contact)

	// Confirm unless --force flag is used
	if !force {
		fmt.Print("\nAre you sure you want to delete this contact? (y/n): ")
		reader := bufio.NewReader(os.Stdin)
		response, _ := reader.ReadString('\n')
		response = strings.TrimSpace(strings.ToLower(response))

		if response != "y" && response != "yes" {
			fmt.Println("Delete cancelled.")
			return nil
		}
	}

	// Delete the contact
	if err := repo.Delete(id); err != nil {
		return fmt.Errorf("failed to delete contact: %w", err)
	}

	printSuccess("Contact deleted (ID: %d)", id)
	return nil
}
