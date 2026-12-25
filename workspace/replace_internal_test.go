package workspace

import (
	"errors"
	"io/fs"
	"os"
	"testing"
)

func TestReplaceWholeRemovesTheStagedFileItCouldNotRename(t *testing.T) {
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if closeErr := root.Close(); closeErr != nil {
			t.Error(closeErr)
		}
	})
	if err := root.Mkdir(AgentsFile, dirMode); err != nil {
		t.Fatal(err)
	}
	if err := replaceWhole(root, AgentsFile, []byte("You are Rho.")); err == nil {
		t.Fatal("a folder was replaced by a file")
	}
	if _, err := root.Lstat(AgentsFile + stagingSuffix); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("lstat of the staged file = %v, want no file", err)
	}
}
