// Package util provides common utility functions used across the application.
package util

// BoolToInt converts a boolean to an integer (1 for true, 0 for false).
// Useful for SQLite which stores booleans as integers.
func BoolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// BoolToString converts a boolean to a string representation.
// Returns "1" for true, "0" for false.
func BoolToString(b bool) string {
	if b {
		return "1"
	}
	return "0"
}
