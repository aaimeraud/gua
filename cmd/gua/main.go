package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/aaimeraud/gua/internal/github"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintf(os.Stderr, "usage: %s <username>\n", os.Args[0])
		os.Exit(1)
	}

	username := strings.TrimSpace(os.Args[1])

	if username == "" {
		fmt.Fprintln(os.Stderr, "username must not be empty")
		os.Exit(1)
	}

	events, err := github.NewClient().FetchEvents(username)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	fmt.Println(len(events))
}
