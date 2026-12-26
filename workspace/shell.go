package workspace

import "strings"

const shellSafeCharacters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789@%+=:,./-_"

// ShellCommand writes argv as one command line for a POSIX shell, the form a CLI
// reads a hook command in. The program is always quoted, so that no word of it is
// taken for an alias or a keyword, and an argument is quoted when it needs to be.
func ShellCommand(argv []string) string {
	words := make([]string, 0, len(argv))
	for index, word := range argv {
		if index == 0 || !isShellSafe(word) {
			word = "'" + strings.ReplaceAll(word, "'", `'\''`) + "'"
		}
		words = append(words, word)
	}
	return strings.Join(words, " ")
}

func isShellSafe(word string) bool {
	return word != "" && strings.Trim(word, shellSafeCharacters) == ""
}
