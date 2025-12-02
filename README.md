# Contact Manager

A command-line contact management application written in Go.

## Features

- Add, update, delete, and search contacts
- List all contacts or view individual details
- Mark contacts as favorites
- Export contacts to JSON, CSV, or vCard formats
- SQLite database for persistent storage
- Input validation for emails and phone numbers

## Requirements

- Go 1.25+
- SQLite3 (CGo)

## Installation

```bash
# Clone the repository
git clone https://github.com/thiago-tanaka/contact-manager-go.git
cd contact-manager-go

# Download dependencies
make deps

# Build
make build
```

## Usage

### Add a contact

```bash
# Required: first name and last name
./contact-manager add -f John -l Doe

# With all fields
./contact-manager add \
  --first-name John \
  --last-name Doe \
  --email john@example.com \
  --phone "555-1234" \
  --address "123 Main St" \
  --notes "Met at conference" \
  --favorite
```

**Flags:**

| Flag | Short | Description |
| --- | --- | --- |
| --first-name | -f | First name (required) |
| --last-name | -l | Last name (required) |
| --email | -e | Email address |
| --phone | -p | Phone number |
| --address | -a | Physical address |
| --notes | -n | Additional notes |
| --favorite | -F | Mark as favorite |

### List contacts

```bash
# List all contacts
./contact-manager list

# Show only favorites
./contact-manager list --favorites

# Sort by name
./contact-manager list --sort name

# Limit results
./contact-manager list --limit 10
```

### Show a contact

```bash
./contact-manager show 1
```

### Search contacts

```bash
# Search by any field
./contact-manager search john
./contact-manager search "@gmail.com"
```

### Update a contact

```bash
# Update specific fields
./contact-manager update 1 --email newemail@example.com
./contact-manager update 1 --favorite
./contact-manager update 1 --no-favorite
```

### Delete a contact

```bash
./contact-manager delete 1

# Skip confirmation
./contact-manager delete 1 --force
```

### Export contacts

```bash
# Export to JSON (default)
./contact-manager export

# Export to CSV
./contact-manager export -f csv

# Export to vCard
./contact-manager export -f vcard

# Export to specific file
./contact-manager export -o mycontacts.json

# Export only favorites
./contact-manager export --favorites

# Print to stdout
./contact-manager export --stdout

# Pretty-print JSON
./contact-manager export --stdout --pretty
```

**Flags:**

| Flag | Short | Description |
| --- | --- | --- |
| --format | -f | Format: json, csv, vcard (default: json) |
| --output | -o | Output file path |
| --favorites | - | Export only favorite contacts |
| --stdout | - | Print to stdout instead of file |
| --pretty | -p | Pretty-print JSON output |

By default, exports are saved to `exports/contacts_YYYYMMDD_HHMMSS.{ext}`.

## Project Structure

```
.
├── cmd/contact-manager/     # Entry point
│   └── main.go              # Switch-based command dispatch
├── internal/
│   ├── cmd/                 # CLI commands (stdlib flag package)
│   │   ├── repository.go    # Factory pattern for DI
│   │   ├── help.go          # Manual help system
│   │   ├── util.go          # Argument reordering helpers
│   │   ├── add.go           # Add command
│   │   ├── list.go          # List command
│   │   ├── show.go          # Show command
│   │   ├── search.go        # Search command
│   │   ├── update.go        # Update command
│   │   ├── delete.go        # Delete command
│   │   ├── export.go        # Export command
│   │   ├── helpers.go       # Display helpers
│   │   └── commands_test.go # Command tests
│   ├── model/               # Data structures
│   │   └── contact.go
│   ├── repository/          # Database layer
│   │   ├── repository.go    # Interface
│   │   └── sqlite.go        # SQLite implementation
│   ├── util/                # Common utilities
│   │   └── util.go          # Helper functions
│   └── validator/           # Input validation
│       └── validator.go
├── data/                    # SQLite database
├── exports/                 # Export files
├── Makefile
├── go.mod
└── go.sum
```

### Architecture Notes

This project uses **Go stdlib only** (no CLI frameworks like Cobra):
- **flag package**: Manual flag parsing with `flag.NewFlagSet()` per command
- **Switch dispatch**: `main.go` routes commands using `switch/case` on `os.Args[1]`
- **Factory pattern**: Repository injection for testable code
- **Argument reordering**: Custom helper to support intuitive CLI interfaces like `update <id> [flags]`

## Development

```bash
# Build
make build

# Run tests
make test

# Run tests (verbose)
make test-v

# Format code
make fmt

# Run linter
make lint

# Clean build artifacts
make clean
```

## Configuration

The database path can be configured via environment variable:

```bash
export CONTACT_DB_PATH=/path/to/contacts.db
./contact-manager list
```

Default path: `data/contacts.db`

## License

MIT
