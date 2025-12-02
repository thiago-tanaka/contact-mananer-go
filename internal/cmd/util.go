package cmd

// reorderArgs moves flags (with their values) before positional arguments.
// Needed because flag package stops parsing after first non-flag argument.
// Example: ["1", "-e", "test@x.com"] → ["-e", "test@x.com", "1"]
func reorderArgs(args []string) []string {
	var flags []string
	var positional []string

	i := 0
	for i < len(args) {
		arg := args[i]

		if len(arg) > 0 && arg[0] == '-' {
			// This is a flag
			flags = append(flags, arg)
			i++

			// Check if next arg is a flag value (doesn't start with -)
			if i < len(args) && (len(args[i]) == 0 || args[i][0] != '-') {
				// This is the flag's value, include it with the flag
				flags = append(flags, args[i])
				i++
			}
		} else {
			// This is a positional argument
			positional = append(positional, arg)
			i++
		}
	}

	return append(flags, positional...)
}
