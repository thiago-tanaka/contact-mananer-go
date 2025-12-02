// Package validator provides input validation for contacts.
package validator

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
)

// Field length limits
const (
	MaxFirstName = 50
	MaxLastName  = 50
	MaxEmail     = 100
	MaxPhone     = 20
	MaxAddress   = 200
	MaxNotes     = 500
)

// ValidateFirstName validates a first name.
func ValidateFirstName(firstName string) error {
	firstName = strings.TrimSpace(firstName)

	if firstName == "" {
		return errors.New("first name is required")
	}
	if len(firstName) > MaxFirstName {
		return fmt.Errorf("too long (max %d characters)", MaxFirstName)
	}
	return nil
}

// ValidateLastName validates a last name.
func ValidateLastName(lastName string) error {
	lastName = strings.TrimSpace(lastName)

	if lastName == "" {
		return errors.New("last name is required")
	}
	if len(lastName) > MaxLastName {
		return fmt.Errorf("too long (max %d characters)", MaxLastName)
	}
	return nil
}

// ValidateEmail validates an email address.
func ValidateEmail(email string) error {
	if len(email) > MaxEmail {
		return fmt.Errorf("too long (max %d characters)", MaxEmail)
	}

	atIdx := strings.Index(email, "@")
	if atIdx <= 0 {
		return errors.New("invalid format (missing @ or @ at start)")
	}

	if strings.Count(email, "@") > 1 {
		return errors.New("invalid format (multiple @ symbols)")
	}

	afterAt := email[atIdx+1:]
	dotIdx := strings.Index(afterAt, ".")
	if dotIdx <= 0 {
		return errors.New("invalid format (missing domain)")
	}

	if strings.HasSuffix(email, ".") {
		return errors.New("invalid format (ends with .)")
	}

	return nil
}

// ValidatePhone validates a phone number.
func ValidatePhone(phone string) error {
	if len(phone) > MaxPhone {
		return fmt.Errorf("too long (max %d characters)", MaxPhone)
	}

	hasDigit := false
	for _, r := range phone {
		if unicode.IsDigit(r) {
			hasDigit = true
			continue
		}
		if r == ' ' || r == '-' || r == '(' || r == ')' || r == '+' {
			continue
		}
		return errors.New("invalid character (only digits, spaces, dashes, parentheses, and + allowed)")
	}

	if !hasDigit {
		return errors.New("must contain at least one digit")
	}

	return nil
}

// ValidateAddress validates a physical address.
func ValidateAddress(address string) error {
	if len(address) > MaxAddress {
		return fmt.Errorf("too long (max %d characters)", MaxAddress)
	}
	return nil
}

// ValidateNotes validates notes field.
func ValidateNotes(notes string) error {
	if len(notes) > MaxNotes {
		return fmt.Errorf("too long (max %d characters)", MaxNotes)
	}
	return nil
}
