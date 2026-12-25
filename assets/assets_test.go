package assets_test

import (
	"errors"
	"io/fs"
	"testing"
	"testing/fstest"

	"github.com/Herrscherd/herrscher-backend-kit/assets"
)

func embedded() fstest.MapFS {
	return fstest.MapFS{
		"ui/index.html":     {Data: []byte("page")},
		"ui/icons/logo.svg": {Data: []byte("logo")},
		"secret.txt":        {Data: []byte("secret")},
	}
}

func TestFolderIsAFileSystem(t *testing.T) {
	if err := fstest.TestFS(assets.Folder{Files: embedded(), Name: "ui"}, "index.html", "icons/logo.svg"); err != nil {
		t.Fatal(err)
	}
}

func TestFolderRefusesWhatLeavesIt(t *testing.T) {
	folder := assets.Folder{Files: embedded(), Name: "ui"}
	for _, name := range []string{"../secret.txt", "/index.html", "icons/../../secret.txt", ""} {
		if _, err := folder.Open(name); !errors.Is(err, fs.ErrInvalid) {
			t.Fatalf("Open(%q) = %v, want fs.ErrInvalid", name, err)
		}
	}
}
