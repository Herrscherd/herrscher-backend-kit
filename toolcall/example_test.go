package toolcall_test

import (
	"fmt"

	"github.com/Herrscherd/herrscher-backend-kit/toolcall"
)

func Example() {
	var calls toolcall.Tracker
	fmt.Println(calls.Begin("call-1", "Bash"))
	fmt.Println(calls.Begin("call-1", "Bash"))
	fmt.Println(calls.Finish("call-1"))
	// Output:
	// true
	// false
	// Bash true
}
