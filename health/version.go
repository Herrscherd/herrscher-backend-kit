package health

import (
	"regexp"
	"strings"
)

const maxVersionLength = 64

var versionNumber = regexp.MustCompile(`^(\d+(?:\.\d+)+)(?:[-+][0-9A-Za-z.-]+)?$`)

// Version returns the bare version number that a CLI prints on its first line, such as "2.1.4" from "2.1.4 (Claude Code)" or "agy version 2.0.0", and empty when no such number is there.
func Version(output string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(output), "\n")
	for _, field := range strings.Fields(line) {
		candidate := strings.TrimPrefix(field, "v")
		if match := versionNumber.FindStringSubmatch(candidate); match != nil && len(candidate) <= maxVersionLength {
			return match[1]
		}
	}
	return ""
}
