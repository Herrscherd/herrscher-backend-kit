package workspace_test

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/Herrscherd/herrscher-backend-kit/workspace"
)

func Example() {
	parent, err := os.MkdirTemp("", "workspace")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer func() {
		if removeErr := os.RemoveAll(parent); removeErr != nil {
			fmt.Println(removeErr)
		}
	}()
	dir := filepath.Join(parent, "session")
	notes := "Prefers short answers."
	err = workspace.Prepare(dir, func(root *os.Root) error {
		if writeErr := workspace.WriteFile(root, ".cli/config.json", []byte("{}")); writeErr != nil {
			return writeErr
		}
		return workspace.WriteAgents(root, "You are Rho.", &notes)
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	agents, err := os.ReadFile(filepath.Join(dir, workspace.AgentsFile))
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(string(agents))
	// Output:
	// You are Rho.
	//
	// # User
	//
	// Prefers short answers.
}
