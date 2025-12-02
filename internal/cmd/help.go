package cmd

import "fmt"

// Version of the contact-manager application
var Version = "1.0.0"

// PrintUsage prints the main help message showing all available commands.
func PrintUsage() {
	fmt.Println("Contact Manager - A CLI application for managing contacts")
	fmt.Println()
	fmt.Println("Usage: contact-manager <command> [OPTIONS]")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("  add        Add a new contact")
	fmt.Println("  list       List all contacts")
	fmt.Println("  show       Show contact details")
	fmt.Println("  search     Search contacts")
	fmt.Println("  update     Update an existing contact")
	fmt.Println("  delete     Delete a contact")
	fmt.Println("  export     Export contacts to file")
	fmt.Println("  help       Show help for a command")
	fmt.Println()
	fmt.Println("Global Options:")
	fmt.Println("  -v, --version    Show version")
	fmt.Println("  -h, --help       Show this help message")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  contact-manager add -f John -l Doe")
	fmt.Println("  contact-manager list --favorites")
	fmt.Println("  contact-manager help add")
	fmt.Println()
	fmt.Println("Use 'contact-manager help <command>' for more information about a command.")
}

// PrintCommandHelp prints help for a specific command.
func PrintCommandHelp(command string) {
	switch command {
	case "add":
		printAddUsage()
	case "list":
		printListUsage()
	case "show":
		printShowUsage()
	case "search":
		printSearchUsage()
	case "update":
		printUpdateUsage()
	case "delete":
		printDeleteUsage()
	case "export":
		printExportUsage()
	default:
		fmt.Printf("Unknown command: %s\n\n", command)
		PrintUsage()
	}
}

func printAddUsage() {
	fmt.Println("Usage: contact-manager add [OPTIONS]")
	fmt.Println()
	fmt.Println("Add a new contact to the database.")
	fmt.Println()
	fmt.Println("Options:")
	fmt.Println("  -f, --first-name STRING    First name (required)")
	fmt.Println("  -l, --last-name STRING     Last name (required)")
	fmt.Println("  -e, --email STRING         Email address")
	fmt.Println("  -p, --phone STRING         Phone number")
	fmt.Println("  -a, --address STRING       Physical address")
	fmt.Println("  -n, --notes STRING         Additional notes")
	fmt.Println("  -F, --favorite             Mark as favorite")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  contact-manager add -f John -l Doe -e john@example.com")
	fmt.Println("  contact-manager add --first-name Jane --last-name Smith --favorite")
}

func printListUsage() {
	fmt.Println("Usage: contact-manager list [OPTIONS]")
	fmt.Println()
	fmt.Println("List all contacts in the database.")
	fmt.Println()
	fmt.Println("Options:")
	fmt.Println("  -F, --favorites            Show only favorite contacts")
	fmt.Println("  -s, --sort STRING          Sort by: id, name, email, created (default: id)")
	fmt.Println("  -l, --limit NUMBER         Limit number of results (0 = no limit)")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  contact-manager list")
	fmt.Println("  contact-manager list --favorites")
	fmt.Println("  contact-manager list --sort name --limit 10")
}

func printShowUsage() {
	fmt.Println("Usage: contact-manager show <id>")
	fmt.Println()
	fmt.Println("Show detailed information about a specific contact.")
	fmt.Println()
	fmt.Println("Arguments:")
	fmt.Println("  id    Contact ID (number)")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  contact-manager show 1")
	fmt.Println("  contact-manager show 42")
}

func printSearchUsage() {
	fmt.Println("Usage: contact-manager search <query>")
	fmt.Println()
	fmt.Println("Search contacts by any field (case-insensitive).")
	fmt.Println()
	fmt.Println("Arguments:")
	fmt.Println("  query    Search term (searches all fields)")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  contact-manager search john")
	fmt.Println("  contact-manager search '@gmail.com'")
}

func printUpdateUsage() {
	fmt.Println("Usage: contact-manager update <id> [OPTIONS]")
	fmt.Println()
	fmt.Println("Update fields of an existing contact.")
	fmt.Println("Only specified fields will be updated.")
	fmt.Println()
	fmt.Println("Arguments:")
	fmt.Println("  id    Contact ID (number)")
	fmt.Println()
	fmt.Println("Options:")
	fmt.Println("  -f, --first-name STRING    First name")
	fmt.Println("  -l, --last-name STRING     Last name")
	fmt.Println("  -e, --email STRING         Email address")
	fmt.Println("  -p, --phone STRING         Phone number")
	fmt.Println("  -a, --address STRING       Physical address")
	fmt.Println("  -n, --notes STRING         Additional notes")
	fmt.Println("  -F, --favorite             Mark as favorite")
	fmt.Println("  --clear-favorite           Remove from favorites")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  contact-manager update 1 --email newemail@example.com")
	fmt.Println("  contact-manager update 1 --favorite")
	fmt.Println("  contact-manager update 1 -f John -l Smith")
}

func printDeleteUsage() {
	fmt.Println("Usage: contact-manager delete <id> [OPTIONS]")
	fmt.Println()
	fmt.Println("Delete a contact from the database.")
	fmt.Println()
	fmt.Println("Arguments:")
	fmt.Println("  id    Contact ID (number)")
	fmt.Println()
	fmt.Println("Options:")
	fmt.Println("  -y, --force    Skip confirmation prompt")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  contact-manager delete 1")
	fmt.Println("  contact-manager delete 5 --force")
}

func printExportUsage() {
	fmt.Println("Usage: contact-manager export [OPTIONS]")
	fmt.Println()
	fmt.Println("Export contacts to a file in various formats.")
	fmt.Println()
	fmt.Println("Options:")
	fmt.Println("  -o, --output STRING        Output file path")
	fmt.Println("  -f, --format STRING        Format: json, csv, vcard (default: json)")
	fmt.Println("  -p, --pretty               Pretty-print JSON output")
	fmt.Println("  --favorites                Export only favorite contacts")
	fmt.Println("  --stdout                   Print to stdout instead of file")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  contact-manager export")
	fmt.Println("  contact-manager export -f csv -o mycontacts.csv")
	fmt.Println("  contact-manager export --format vcard --favorites")
	fmt.Println("  contact-manager export --stdout --pretty")
}
