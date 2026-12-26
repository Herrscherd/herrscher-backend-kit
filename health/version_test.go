package health_test

import (
	"strings"
	"testing"

	"github.com/Herrscherd/herrscher-backend-kit/health"
)

func TestVersionKeepsOnlyTheNumber(t *testing.T) {
	for name, tc := range map[string]struct {
		output string
		want   string
	}{
		"product after the number":  {"2.1.357 (Claude Code)\n", "2.1.357"},
		"product before the number": {"agy version 2.0.0", "2.0.0"},
		"v prefix":                  {"v1.4.2\n", "1.4.2"},
		"prerelease":                {"0.9.0-beta.3\n", "0.9.0"},
		"build suffix":              {"2026.05.04-abc1234\n", "2026.05.04"},
		"second line ignored":       {"no number here\n1.2.3\n", ""},
		"not a version":             {"unexpected output", ""},
		"empty":                     {"", ""},
		"too long":                  {strings.Repeat("1.", 40) + "1", ""},
	} {
		t.Run(name, func(t *testing.T) {
			if got := health.Version(tc.output); got != tc.want {
				t.Fatalf("Version(%q) = %q, want %q", tc.output, got, tc.want)
			}
		})
	}
}
