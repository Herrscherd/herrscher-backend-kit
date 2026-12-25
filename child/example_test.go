package child_test

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/Herrscherd/herrscher-backend-kit/child"
)

func Example() {
	formatter := child.Command{Argv: child.SplitCommand("", "gofmt")}
	run, err := formatter.Start(context.Background(), "package   demo", os.Stderr)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer run.Stop()
	formatted, err := child.Read(run, io.ReadAll)
	if err != nil {
		fmt.Println(err)
		return
	}
	if err := run.Wait(); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(string(formatted))
	// Output: package demo
}
