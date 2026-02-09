// Package banner provides version banner display for the CLI.
package banner

import "fmt"

// Print displays the version banner with build information.
func Print(version, commit, buildTime string) {
	fmt.Printf("ccli %s (commit: %s, built: %s)\n", version, commit, buildTime)
}

// PrintSimple displays just the version string.
func PrintSimple(version string) {
	fmt.Printf("ccli %s\n", version)
}
