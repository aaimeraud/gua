package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintf(os.Stderr, "usage: %s <username>\n", os.Args[0])
		os.Exit(1)
	}

	username := strings.ReplaceAll(os.Args[1], " ", "")

	if username == "" {
		fmt.Fprintln(os.Stderr, "A username can't be an empty string")
		os.Exit(1)
	}

	fmt.Fprintln(os.Stdout, username)
}
