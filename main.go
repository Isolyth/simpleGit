package main

import (
	"fmt"
	"os"
	"strings"

	"simplegit/internal/git"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	g := git.New()

	switch os.Args[1] {
	case "commit":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "error: commit message required")
			fmt.Fprintln(os.Stderr, "usage: sg commit \"your message\"")
			os.Exit(1)
		}
		msg := strings.Join(os.Args[2:], " ")
		if err := g.Commit(msg); err != nil {
			fmt.Fprintf(os.Stderr, "error: %s\n", err)
			os.Exit(1)
		}
	case "push":
		if err := g.Push(); err != nil {
			fmt.Fprintf(os.Stderr, "error: %s\n", err)
			os.Exit(1)
		}
	case "pull":
		if err := g.Pull(); err != nil {
			fmt.Fprintf(os.Stderr, "error: %s\n", err)
			os.Exit(1)
		}
	case "sync":
		if err := g.Sync(); err != nil {
			fmt.Fprintf(os.Stderr, "error: %s\n", err)
			os.Exit(1)
		}
	case "status":
		if err := g.Status(); err != nil {
			fmt.Fprintf(os.Stderr, "error: %s\n", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("sg - dead simple git")
	fmt.Println()
	fmt.Println("usage:")
	fmt.Println("  sg commit \"message\"  Stage all changes and commit")
	fmt.Println("  sg push              Push current branch to origin")
	fmt.Println("  sg pull              Pull current branch from origin")
	fmt.Println("  sg sync              Pull then push current branch")
	fmt.Println("  sg status            Show repo status")
}
