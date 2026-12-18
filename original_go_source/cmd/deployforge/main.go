package main

import (
	"fmt"
	"os"

	"github.com/example/deployforge/internal/engine"
)

func main() {
	if len(os.Args) < 2 {
		printHelp()
		os.Exit(1)
	}

	cmd := os.Args[1]
	args := os.Args[2:]

	switch cmd {
	case "apply":
		if len(args) < 1 {
			fmt.Fprintln(os.Stderr, "error: manifest path required")
			os.Exit(1)
		}
		silent := hasFlag(args, "--silent")
		if err := engine.Apply(args[0], silent); err != nil {
			fmt.Fprintf(os.Stderr, "deploy failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("✓ Deployment completed successfully")

	case "rollback":
		if len(args) < 1 {
			fmt.Fprintln(os.Stderr, "error: package name required")
			os.Exit(1)
		}
		if err := engine.Rollback(args[0]); err != nil {
			fmt.Fprintf(os.Stderr, "rollback failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("✓ Rollback completed")

	case "status":
		name := ""
		if len(args) > 0 {
			name = args[0]
		}
		engine.Status(name)

	case "version":
		fmt.Println("DeployForge v0.2.0")

	case "help", "-h", "--help":
		printHelp()

	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", cmd)
		printHelp()
		os.Exit(1)
	}
}

func hasFlag(args []string, flag string) bool {
	for _, a := range args {
		if a == flag {
			return true
		}
	}
	return false
}

func printHelp() {
	fmt.Print(`DeployForge – Enterprise Deployment Toolkit

Usage:
  deployforge <command> [options]

Commands:
  apply <manifest.yaml> [--silent]   Execute a deployment pipeline
  rollback <name>                    Revert the last successful deployment
  status [name]                      Show installation status
  version                            Print version
  help                               Show this message

Examples:
  deployforge apply examples/agent.yaml
  deployforge apply examples/agent.yaml --silent
  deployforge rollback analytics-agent
  deployforge status
`)
}
