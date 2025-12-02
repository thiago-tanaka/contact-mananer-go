package cmd

import (
	"fmt"

	"contact-manager/internal/model"
)

// ANSI color codes
const (
	colorReset  = "\033[0m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
)

// printContact prints a single contact in detailed format.
func printContact(c *model.Contact) {
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Printf("ID:          %d\n", c.ID)

	if c.IsFavorite {
		fmt.Printf("Name:        %s%s *%s\n", colorYellow, c.FullName(), colorReset)
	} else {
		fmt.Printf("Name:        %s\n", c.FullName())
	}

	printField("Email", c.Email)
	printField("Phone", c.Phone)
	printField("Address", c.Address)
	if c.Notes != "" {
		fmt.Printf("Notes:       %s\n", c.Notes)
	}
	fmt.Printf("Created:     %s\n", c.CreatedAt.Format("2006-01-02 15:04:05"))
	fmt.Printf("Updated:     %s\n", c.UpdatedAt.Format("2006-01-02 15:04:05"))
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
}

// printField prints a field with (none) if empty.
func printField(label, value string) {
	if value == "" {
		value = "(none)"
	}
	fmt.Printf("%-12s %s\n", label+":", value)
}

// printContactCompact prints a contact in single-line format.
func printContactCompact(c *model.Contact) {
	favorite := ""
	if c.IsFavorite {
		fmt.Print(colorYellow)
		favorite = " *"
	}

	email := c.Email
	if email == "" {
		email = "-"
	}
	phone := c.Phone
	if phone == "" {
		phone = "-"
	}

	fmt.Printf("%-4d | %-30s | %-30s | %-15s%s\n",
		c.ID,
		truncate(c.FullName(), 30),
		truncate(email, 30),
		truncate(phone, 15),
		favorite,
	)

	if c.IsFavorite {
		fmt.Print(colorReset)
	}
}

// printTableHeader prints the header for list output.
func printTableHeader() {
	fmt.Printf("%-4s | %-30s | %-30s | %-15s\n", "ID", "Name", "Email", "Phone")
	fmt.Println("─────┼────────────────────────────────┼────────────────────────────────┼────────────────")
}

// truncate shortens a string to maxLen, adding "..." if needed.
func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return s[:maxLen]
	}
	return s[:maxLen-3] + "..."
}

// printSuccess prints a success message in green.
func printSuccess(format string, args ...interface{}) {
	fmt.Printf("%sSuccess:%s %s\n", colorGreen, colorReset, fmt.Sprintf(format, args...))
}

// printWarning prints a warning message in yellow.
func printWarning(format string, args ...interface{}) {
	fmt.Printf("%sWarning:%s %s\n", colorYellow, colorReset, fmt.Sprintf(format, args...))
}
