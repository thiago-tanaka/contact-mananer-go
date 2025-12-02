// Package main is the entry point for the contact-manager CLI.
// Uses switch statement to route commands to their handler functions.
package main

import (
	"fmt"
	"os"

	"contact-manager/internal/cmd"
)

func main() {
	// Check if command provided
	if len(os.Args) < 2 {
		cmd.PrintUsage()
		os.Exit(0)
	}

	command := os.Args[1]

	// Handle special global flags
	if command == "--version" || command == "-v" {
		fmt.Printf("contact-manager version %s\n", cmd.Version)
		os.Exit(0)
	}

	if command == "help" || command == "--help" || command == "-h" {
		if len(os.Args) > 2 {
			// Help for specific command: contact-manager help add
			cmd.PrintCommandHelp(os.Args[2])
		} else {
			// General help
			cmd.PrintUsage()
		}
		os.Exit(0)
	}

	// Dispatch to command functions
	var err error
	switch command {
	case "add":
		err = cmd.CmdAdd(os.Args[2:])
	case "list":
		err = cmd.CmdList(os.Args[2:])
	case "show":
		err = cmd.CmdShow(os.Args[2:])
	case "search":
		err = cmd.CmdSearch(os.Args[2:])
	case "update":
		err = cmd.CmdUpdate(os.Args[2:])
	case "delete":
		err = cmd.CmdDelete(os.Args[2:])
	case "export":
		err = cmd.CmdExport(os.Args[2:])
	case "serve":
		err = cmd.CmdServe(os.Args[2:])
	default:
		fmt.Fprintf(os.Stderr, "Error: unknown command '%s'\n\n", command)
		cmd.PrintUsage()
		os.Exit(1)
	}

	// Handle errors from commands
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
