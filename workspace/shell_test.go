package workspace_test

import (
	"testing"

	"github.com/Herrscherd/herrscher-backend-kit/workspace"
)

func TestShellCommandQuotesWhatAShellWouldRead(t *testing.T) {
	for name, tc := range map[string]struct {
		argv []string
		want string
	}{
		"nothing":        {nil, ``},
		"program alone":  {[]string{"herrscher"}, `'herrscher'`},
		"safe argument":  {[]string{"herrscher", "--state=/run/a_b"}, `'herrscher' --state=/run/a_b`},
		"spaces":         {[]string{"/opt/my tools/x", "a b"}, `'/opt/my tools/x' 'a b'`},
		"empty argument": {[]string{"x", ""}, `'x' ''`},
		"quote":          {[]string{"x", "it's"}, `'x' 'it'\''s'`},
		"expansion":      {[]string{"x", "$(id)", "a;b", "~"}, `'x' '$(id)' 'a;b' '~'`},
		"other alphabet": {[]string{"x", "é"}, `'x' 'é'`},
	} {
		t.Run(name, func(t *testing.T) {
			if got := workspace.ShellCommand(tc.argv); got != tc.want {
				t.Fatalf("ShellCommand(%q) = %s, want %s", tc.argv, got, tc.want)
			}
		})
	}
}
