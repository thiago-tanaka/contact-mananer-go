# Contact Manager

A contact management application written in Go with both CLI and web interfaces.

## Features

### CLI Features
- Add, update, delete, and search contacts
- List all contacts or view individual details
- Mark contacts as favorites
- Export contacts to JSON, CSV, or vCard formats
- Input validation for emails and phone numbers

### Web Features
- HTTP server with REST API
- Single-page web interface (HTML/CSS/JavaScript)
- Full CRUD operations via API
- Graceful shutdown support
- CORS-enabled for API access

### General
- SQLite database for persistent storage
- Reuses same repository layer for CLI and web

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

### Web Interface

Start the HTTP server:

```bash
# Start server on default port (8080)
./contact-manager serve

# Start on custom port
./contact-manager serve --port 3000

# Bind to specific host
./contact-manager serve --host 0.0.0.0 --port 8080

# Using Makefile
make serve
```

Then open your browser at `http://localhost:8080`

**Web Interface Preview:**

<img src="docs/images/web-interface.png" alt="Web Interface" width="500">

#### REST API Endpoints

| Method | Endpoint | Description |
| --- | --- | --- |
| GET | `/api/contacts` | List all contacts |
| GET | `/api/contacts/{id}` | Get contact by ID |
| POST | `/api/contacts` | Create new contact |
| PUT | `/api/contacts/{id}` | Update contact |
| DELETE | `/api/contacts/{id}` | Delete contact |

**Example API usage:**

```bash
# List all contacts
curl http://localhost:8080/api/contacts

# Get contact by ID
curl http://localhost:8080/api/contacts/1

# Create contact
curl -X POST http://localhost:8080/api/contacts \
  -H "Content-Type: application/json" \
  -d '{
    "first_name": "John",
    "last_name": "Doe",
    "email": "john@example.com",
    "phone": "555-1234",
    "is_favorite": false
  }'

# Update contact
curl -X PUT http://localhost:8080/api/contacts/1 \
  -H "Content-Type: application/json" \
  -d '{"email": "newemail@example.com"}'

# Delete contact
curl -X DELETE http://localhost:8080/api/contacts/1
```

The server supports graceful shutdown (Ctrl+C) and will wait up to 10 seconds for ongoing requests to complete.

---

### CLI Interface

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
│   │   ├── serve.go         # Serve command (HTTP server)
│   │   ├── add.go           # Add command
│   │   ├── list.go          # List command
│   │   ├── show.go          # Show command
│   │   ├── search.go        # Search command
│   │   ├── update.go        # Update command
│   │   ├── delete.go        # Delete command
│   │   ├── export.go        # Export command
│   │   ├── helpers.go       # Display helpers
│   │   └── commands_test.go # Command tests
│   ├── server/              # HTTP server (stdlib net/http)
│   │   ├── server.go        # Server setup & graceful shutdown
│   │   ├── routes.go        # Route registration
│   │   ├── handlers.go      # HTTP handlers (CRUD)
│   │   ├── request.go       # Request/response structs
│   │   └── middleware.go    # CORS middleware
│   ├── model/               # Data structures
│   │   └── contact.go
│   ├── repository/          # Database layer
│   │   ├── repository.go    # Interface
│   │   └── sqlite.go        # SQLite implementation
│   ├── util/                # Common utilities
│   │   └── util.go          # Helper functions
│   └── validator/           # Input validation
│       └── validator.go
├── web/                     # Web interface
│   └── index.html           # SPA with vanilla JS
├── docs/                    # Documentation
│   └── images/              # Screenshots and images
│       └── web-interface.png
├── data/                    # SQLite database
├── exports/                 # Export files
├── Makefile
├── go.mod
└── go.sum
```

### Architecture Notes

This project uses **Go stdlib only** (no frameworks):

**CLI:**
- **flag package**: Manual flag parsing with `flag.NewFlagSet()` per command
- **Switch dispatch**: `main.go` routes commands using `switch/case` on `os.Args[1]`
- **Argument reordering**: Custom helper to support intuitive CLI interfaces like `update <id> [flags]`

**Web Server:**
- **net/http package**: Built-in HTTP server (no Gin, Echo, etc.)
- **Manual routing**: stdlib `ServeMux` with method switching
- **Graceful shutdown**: Context-based timeout handling
- **Vanilla JavaScript**: No frontend frameworks, plain HTML/CSS/JS

**Shared:**
- **Factory pattern**: Repository injection for testable code
- **Same repository layer**: CLI and web share database access
- **Same validation**: Both interfaces use identical validation functions

## Development

```bash
# Build
make build

# Run web server
make serve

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

# Clean database
make clean-db

# Reset database (remove and recreate)
make reset-db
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
