// Command avatar generates a Bithomp PNG from a string.
package main

import (
	"bytes"
	"fmt"
	"io"
	"os"

	"github.com/Bithomp/avatar-go/avatar"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stderr))
}

func run(args []string, stderr io.Writer) int {
	const usage = "Usage: avatar <string> <filename.png>"
	switch {
	case len(args) == 0 || args[0] == "" || len(args) > 2:
		fmt.Fprintln(stderr, usage)
		return 2
	case len(args) == 1 || args[1] == "":
		fmt.Fprintln(stderr, usage)
		return 3
	}

	var buf bytes.Buffer
	if err := avatar.WritePNG(&buf, args[0]); err != nil {
		fmt.Fprintln(stderr, "avatar:", err)
		return 1
	}
	if err := os.WriteFile(args[1], buf.Bytes(), 0666); err != nil {
		fmt.Fprintln(stderr, "avatar:", err)
		return 1
	}
	return 0
}
