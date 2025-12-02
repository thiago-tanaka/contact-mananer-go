package cmd

import (
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"contact-manager/internal/model"
	"contact-manager/internal/util"
)

const exportDir = "exports"

// CmdExport exports contacts to JSON, CSV, or vCard format.
func CmdExport(args []string) error {
	// Create flag set
	fs := flag.NewFlagSet("export", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	// Define flags
	var (
		output    string
		format    string
		pretty    bool
		favorites bool
		stdout    bool
	)

	// Register long flags
	fs.StringVar(&output, "output", "", "Output file (default: auto-generated in exports/)")
	fs.StringVar(&format, "format", "json", "Export format: json, csv, or vcard")
	fs.BoolVar(&pretty, "pretty", false, "Pretty-print JSON output")
	fs.BoolVar(&favorites, "favorites", false, "Export only favorite contacts")
	fs.BoolVar(&stdout, "stdout", false, "Print to stdout instead of file")

	// Register short flag aliases
	fs.StringVar(&output, "o", "", "")
	fs.StringVar(&format, "f", "json", "")
	fs.BoolVar(&pretty, "p", false, "")

	// Custom usage
	fs.Usage = func() {
		printExportUsage()
	}

	// Parse flags
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			fs.Usage()
			return nil
		}
		return err
	}

	// No positional arguments expected
	if fs.NArg() > 0 {
		return fmt.Errorf("export does not accept positional arguments")
	}

	// Get repository
	repo, err := getRepository()
	if err != nil {
		return fmt.Errorf("failed to open repository: %w", err)
	}
	defer repo.Close()

	// Get contacts
	var contacts []*model.Contact
	if favorites {
		contacts, err = repo.FindFavorites()
	} else {
		contacts, err = repo.FindAll()
	}
	if err != nil {
		return fmt.Errorf("failed to get contacts: %w", err)
	}

	if len(contacts) == 0 {
		printWarning("No contacts to export")
		return nil
	}

	// Export to specified format
	var data []byte
	switch strings.ToLower(format) {
	case "json":
		data, err = exportJSON(contacts, pretty)
	case "csv":
		data, err = exportCSV(contacts)
	case "vcard":
		data, err = exportVCard(contacts)
	default:
		return fmt.Errorf("unknown format: %s (supported: json, csv, vcard)", format)
	}
	if err != nil {
		return fmt.Errorf("failed to export: %w", err)
	}

	// Output to stdout or file
	if stdout {
		fmt.Print(string(data))
	} else {
		outputPath := output
		if outputPath == "" {
			outputPath = generateExportPath(format)
		} else {
			outputPath = normalizeExportPath(outputPath, format)
		}

		dir := filepath.Dir(outputPath)
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create directory: %w", err)
		}

		if err := os.WriteFile(outputPath, data, 0644); err != nil {
			return fmt.Errorf("failed to write file: %w", err)
		}
		printSuccess("Exported %d contacts to %s (%s format)", len(contacts), outputPath, format)
	}

	return nil
}

func generateExportPath(format string) string {
	ext := getExtensionForFormat(format)
	timestamp := time.Now().Format("20060102_150405")
	filename := fmt.Sprintf("contacts_%s.%s", timestamp, ext)
	return filepath.Join(exportDir, filename)
}

func normalizeExportPath(path, format string) string {
	ext := getExtensionForFormat(format)

	if !filepath.IsAbs(path) {
		path = filepath.Join(exportDir, path)
	}

	if !hasCorrectExtension(path, ext) {
		path = path + "." + ext
	}

	return path
}

func getExtensionForFormat(format string) string {
	switch strings.ToLower(format) {
	case "csv":
		return "csv"
	case "vcard":
		return "vcf"
	default:
		return "json"
	}
}

func hasCorrectExtension(path, ext string) bool {
	return strings.HasSuffix(strings.ToLower(path), "."+ext)
}

func exportJSON(contacts []*model.Contact, pretty bool) ([]byte, error) {
	if pretty {
		return json.MarshalIndent(contacts, "", "  ")
	}
	return json.Marshal(contacts)
}

func exportCSV(contacts []*model.Contact) ([]byte, error) {
	var buf strings.Builder
	writer := csv.NewWriter(&buf)

	header := []string{
		"id", "first_name", "last_name", "email", "phone",
		"address", "notes", "is_favorite", "created_at", "updated_at",
	}
	if err := writer.Write(header); err != nil {
		return nil, fmt.Errorf("failed to write CSV header: %w", err)
	}

	for _, c := range contacts {
		record := []string{
			strconv.Itoa(c.ID),
			c.FirstName,
			c.LastName,
			c.Email,
			c.Phone,
			c.Address,
			c.Notes,
			util.BoolToString(c.IsFavorite),
			strconv.FormatInt(c.CreatedAt.Unix(), 10),
			strconv.FormatInt(c.UpdatedAt.Unix(), 10),
		}
		if err := writer.Write(record); err != nil {
			return nil, fmt.Errorf("failed to write CSV record: %w", err)
		}
	}

	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, fmt.Errorf("CSV writer error: %w", err)
	}

	return []byte(buf.String()), nil
}

func exportVCard(contacts []*model.Contact) ([]byte, error) {
	var buf strings.Builder

	for i, c := range contacts {
		buf.WriteString("BEGIN:VCARD\n")
		buf.WriteString("VERSION:3.0\n")

		fmt.Fprintf(&buf, "FN:%s %s\n", c.FirstName, c.LastName)
		fmt.Fprintf(&buf, "N:%s;%s;;;\n", c.LastName, c.FirstName)

		if c.Email != "" {
			fmt.Fprintf(&buf, "EMAIL;TYPE=INTERNET:%s\n", c.Email)
		}
		if c.Phone != "" {
			fmt.Fprintf(&buf, "TEL;TYPE=VOICE:%s\n", c.Phone)
		}
		if c.Address != "" {
			fmt.Fprintf(&buf, "ADR;TYPE=HOME:;;%s;;;;\n", c.Address)
		}
		if c.Notes != "" {
			fmt.Fprintf(&buf, "NOTE:%s\n", c.Notes)
		}
		if c.IsFavorite {
			buf.WriteString("X-FAVORITE:1\n")
		}

		buf.WriteString("END:VCARD\n")

		if i < len(contacts)-1 {
			buf.WriteString("\n")
		}
	}

	return []byte(buf.String()), nil
}
