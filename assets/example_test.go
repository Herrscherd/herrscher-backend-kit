package assets_test

import (
	"fmt"
	"io/fs"
	"testing/fstest"

	"github.com/Herrscherd/herrscher-backend-kit/assets"
)

func Example() {
	embedded := fstest.MapFS{"setup/en.json": {Data: []byte(`{"about":"Runs the CLI."}`)}}
	text, err := fs.ReadFile(assets.Folder{Files: embedded, Name: "setup"}, "en.json")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(string(text))
	// Output: {"about":"Runs the CLI."}
}
