package health_test

import (
	"context"
	"fmt"
	"os/exec"

	"github.com/Herrscherd/herrscher-backend-kit/health"
)

func Example() {
	ctx := context.Background()
	report := health.Connected()
	if err := exec.CommandContext(ctx, "a-cli-nobody-installed", "status").Run(); err != nil {
		report = health.CommandFailure(ctx, err)
	}
	fmt.Println(report.State, report.Detail.Args[0].Value())
	// Output: off command not found
}
