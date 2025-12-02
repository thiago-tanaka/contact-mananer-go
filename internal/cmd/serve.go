package cmd

import (
	"flag"
	"fmt"
	"io"

	"contact-manager/internal/server"
)

// CmdServe starts the web server
func CmdServe(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	// Flags
	var (
		port int
		host string
	)

	fs.IntVar(&port, "port", 8080, "Port to listen on")
	fs.StringVar(&host, "host", "localhost", "Host to bind to")
	fs.IntVar(&port, "p", 8080, "")
	fs.StringVar(&host, "h", "localhost", "")

	// Custom usage
	fs.Usage = func() {
		printServeUsage()
	}

	// Parse
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			fs.Usage()
			return nil
		}
		return err
	}

	// Validate port
	if port < 1 || port > 65535 {
		return fmt.Errorf("invalid port: must be between 1 and 65535")
	}

	// Start server
	addr := fmt.Sprintf("%s:%d", host, port)
	return server.Start(addr)
}

func printServeUsage() {
	fmt.Println("Usage: contact-manager serve [OPTIONS]")
	fmt.Println()
	fmt.Println("Start HTTP server with web interface and REST API")
	fmt.Println()
	fmt.Println("Options:")
	fmt.Println("  -p, --port <port>    Port to listen on (default: 8080)")
	fmt.Println("  -h, --host <host>    Host to bind to (default: localhost)")
	fmt.Println()
	fmt.Println("API Endpoints:")
	fmt.Println("  GET    /api/contacts        List all contacts")
	fmt.Println("  GET    /api/contacts/{id}   Get contact by ID")
	fmt.Println("  POST   /api/contacts        Create new contact")
	fmt.Println("  PUT    /api/contacts/{id}   Update contact")
	fmt.Println("  DELETE /api/contacts/{id}   Delete contact")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  contact-manager serve")
	fmt.Println("  contact-manager serve --port 3000")
	fmt.Println("  contact-manager serve -p 9000 -h 0.0.0.0")
}
