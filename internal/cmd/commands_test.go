package cmd

import (
	"os"
	"testing"

	"contact-manager/internal/repository"
)

// Test Setup - Uses environment variable to configure test database.

const testDB = "/tmp/test_commands_stdlib.db"

// setupTest creates a clean test environment
func setupTest(t *testing.T) {
	t.Helper()

	os.Remove(testDB)
	os.Setenv("CONTACT_DB_PATH", testDB)

	t.Cleanup(func() {
		os.Remove(testDB)
		os.Unsetenv("CONTACT_DB_PATH")
	})
}

// Helper to get repository for test assertions
func getTestRepo(t *testing.T) repository.Repository {
	t.Helper()
	repo, err := getRepository()
	if err != nil {
		t.Fatalf("failed to get test repo: %v", err)
	}
	return repo
}

// Test Add Command
func TestCmdAdd_Valid(t *testing.T) {
	setupTest(t)

	// Direct function call with args
	err := CmdAdd([]string{"-f", "John", "-l", "Doe"})
	if err != nil {
		t.Errorf("expected success, got error: %v", err)
	}

	// Verify contact was added
	repo := getTestRepo(t)
	defer repo.Close()

	count, _ := repo.Count()
	if count != 1 {
		t.Errorf("expected 1 contact, got %d", count)
	}
}

func TestCmdAdd_LongFlags(t *testing.T) {
	setupTest(t)

	err := CmdAdd([]string{"--first-name", "Jane", "--last-name", "Smith", "--email", "jane@example.com"})
	if err != nil {
		t.Errorf("expected success, got error: %v", err)
	}

	repo := getTestRepo(t)
	defer repo.Close()

	contact, _ := repo.FindByID(1)
	if contact.FirstName != "Jane" || contact.Email != "jane@example.com" {
		t.Errorf("contact fields not set correctly")
	}
}

func TestCmdAdd_MissingRequired(t *testing.T) {
	setupTest(t)

	err := CmdAdd([]string{"-f", "John"}) // Missing last name
	if err == nil {
		t.Error("expected error for missing required field")
	}
}

// Test Show Command
func TestCmdShow_Existing(t *testing.T) {
	setupTest(t)

	// Add a contact first
	CmdAdd([]string{"-f", "John", "-l", "Doe"})

	// Show it
	err := CmdShow([]string{"1"})
	if err != nil {
		t.Errorf("expected success, got error: %v", err)
	}
}

func TestCmdShow_NotFound(t *testing.T) {
	setupTest(t)

	err := CmdShow([]string{"999"})
	if err == nil {
		t.Error("expected error for non-existent contact")
	}
}

func TestCmdShow_InvalidID(t *testing.T) {
	setupTest(t)

	err := CmdShow([]string{"abc"})
	if err == nil {
		t.Error("expected error for invalid ID")
	}
}

// Test List Command
func TestCmdList_Empty(t *testing.T) {
	setupTest(t)

	// Should not error on empty database
	err := CmdList([]string{})
	if err != nil {
		t.Errorf("expected success, got error: %v", err)
	}
}

func TestCmdList_WithContacts(t *testing.T) {
	setupTest(t)

	// Add some contacts
	CmdAdd([]string{"-f", "John", "-l", "Doe"})
	CmdAdd([]string{"-f", "Jane", "-l", "Smith", "-F"}) // Favorite

	err := CmdList([]string{})
	if err != nil {
		t.Errorf("expected success, got error: %v", err)
	}
}

func TestCmdList_Favorites(t *testing.T) {
	setupTest(t)

	CmdAdd([]string{"-f", "John", "-l", "Doe"})
	CmdAdd([]string{"-f", "Jane", "-l", "Smith", "--favorite"})

	err := CmdList([]string{"--favorites"})
	if err != nil {
		t.Errorf("expected success, got error: %v", err)
	}
}

func TestCmdList_WithLimit(t *testing.T) {
	setupTest(t)

	// Add multiple contacts
	for i := 0; i < 5; i++ {
		CmdAdd([]string{"-f", "User", "-l", "Test"})
	}

	err := CmdList([]string{"--limit", "2"})
	if err != nil {
		t.Errorf("expected success, got error: %v", err)
	}
}

// Test Search Command
func TestCmdSearch_Found(t *testing.T) {
	setupTest(t)

	CmdAdd([]string{"-f", "John", "-l", "Doe", "-e", "john@example.com"})

	err := CmdSearch([]string{"john"})
	if err != nil {
		t.Errorf("expected success, got error: %v", err)
	}
}

func TestCmdSearch_NotFound(t *testing.T) {
	setupTest(t)

	CmdAdd([]string{"-f", "John", "-l", "Doe"})

	err := CmdSearch([]string{"nonexistent"})
	if err != nil {
		t.Errorf("expected success (no matches), got error: %v", err)
	}
}

// Test Update Command
func TestCmdUpdate_Email(t *testing.T) {
	setupTest(t)

	// Add contact
	CmdAdd([]string{"-f", "John", "-l", "Doe"})

	// Update email
	err := CmdUpdate([]string{"1", "-e", "newemail@example.com"})
	if err != nil {
		t.Errorf("expected success, got error: %v", err)
	}

	// Verify
	repo := getTestRepo(t)
	defer repo.Close()

	contact, _ := repo.FindByID(1)
	if contact.Email != "newemail@example.com" {
		t.Errorf("expected email to be updated, got %s", contact.Email)
	}
	// First and last name should remain unchanged
	if contact.FirstName != "John" || contact.LastName != "Doe" {
		t.Error("other fields should not change")
	}
}

func TestCmdUpdate_Favorite(t *testing.T) {
	setupTest(t)

	CmdAdd([]string{"-f", "John", "-l", "Doe"})

	// Mark as favorite
	err := CmdUpdate([]string{"1", "-F"})
	if err != nil {
		t.Errorf("expected success, got error: %v", err)
	}

	repo := getTestRepo(t)
	defer repo.Close()

	contact, _ := repo.FindByID(1)
	if !contact.IsFavorite {
		t.Error("expected IsFavorite = true")
	}
}

// Test Delete Command
func TestCmdDelete_WithForce(t *testing.T) {
	setupTest(t)

	CmdAdd([]string{"-f", "John", "-l", "Doe"})

	// Delete with force flag (no confirmation)
	err := CmdDelete([]string{"1", "--force"})
	if err != nil {
		t.Errorf("expected success, got error: %v", err)
	}

	// Verify deleted
	repo := getTestRepo(t)
	defer repo.Close()

	count, _ := repo.Count()
	if count != 0 {
		t.Errorf("expected 0 contacts after delete, got %d", count)
	}
}

func TestCmdDelete_NotFound(t *testing.T) {
	setupTest(t)

	err := CmdDelete([]string{"999", "-y"})
	if err == nil {
		t.Error("expected error for non-existent contact")
	}
}

// Test Export Command
func TestCmdExport_JSON(t *testing.T) {
	setupTest(t)

	CmdAdd([]string{"-f", "John", "-l", "Doe"})

	// Export to stdout to avoid file I/O in test
	err := CmdExport([]string{"--stdout", "-f", "json"})
	if err != nil {
		t.Errorf("expected success, got error: %v", err)
	}
}

func TestCmdExport_CSV(t *testing.T) {
	setupTest(t)

	CmdAdd([]string{"-f", "John", "-l", "Doe"})

	err := CmdExport([]string{"--stdout", "--format", "csv"})
	if err != nil {
		t.Errorf("expected success, got error: %v", err)
	}
}

func TestCmdExport_VCard(t *testing.T) {
	setupTest(t)

	CmdAdd([]string{"-f", "John", "-l", "Doe", "-e", "john@example.com"})

	err := CmdExport([]string{"--stdout", "-f", "vcard"})
	if err != nil {
		t.Errorf("expected success, got error: %v", err)
	}
}

func TestCmdExport_Empty(t *testing.T) {
	setupTest(t)

	// Export with no contacts should not error
	err := CmdExport([]string{"--stdout"})
	if err != nil {
		t.Errorf("expected success (warning), got error: %v", err)
	}
}
