// Command avatar generates a Bithomp PNG from a string.
package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/Bithomp/avatar-go/avatar"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stderr))
}

func run(args []string, stderr io.Writer) int {
	const usage = "Usage: avatar [-size pixels] <string> <filename.png>"
	size := avatar.Size
	// Only interpret the size option. Other dash-prefixed text is literal.
	if len(args) > 0 {
		name, value, inline := strings.Cut(args[0], "=")
		if name == "-size" || name == "--size" {
			args = args[1:]
			if !inline && len(args) > 0 {
				value, args = args[0], args[1:]
			}
			var err error
			size, err = strconv.Atoi(value)
			if err != nil || size < 1 || size > avatar.MaxSize {
				fmt.Fprintf(stderr, "avatar: size must be between 1 and %d pixels\n", avatar.MaxSize)
				return 2
			}
		}
	}
	if len(args) > 2 && args[0] == "--" {
		args = args[1:]
	}
	switch {
	case len(args) == 0 || args[0] == "" || len(args) > 2:
		fmt.Fprintln(stderr, usage)
		return 2
	case len(args) == 1 || args[1] == "":
		fmt.Fprintln(stderr, usage)
		return 3
	}

	var buf bytes.Buffer
	if err := avatar.WritePNGWithSize(&buf, args[0], size); err != nil {
		fmt.Fprintln(stderr, "avatar:", err)
		return 1
	}
	if err := os.WriteFile(args[1], buf.Bytes(), 0666); err != nil {
		fmt.Fprintln(stderr, "avatar:", err)
		return 1
	}
	return 0
}
