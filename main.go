package main

import (
	"fmt"
	"os"

	"github.com/kelly-leon/Developer-Experience/internal/deadlinks"
	"github.com/kelly-leon/Developer-Experience/internal/envcheck"
	"github.com/kelly-leon/Developer-Experience/internal/gitignore"
	"github.com/kelly-leon/Developer-Experience/internal/migsafe"
	"github.com/kelly-leon/Developer-Experience/internal/portkill"
)

func printHelp() {
	fmt.Println(`🚀 dx — Developer Experience CLI

  One small command line. Five useful developer tools.

  USAGE
    dx <command> [arguments]

  COMMANDS
    env       Check for missing environment variables
    port      Find and kill processes by port, PID, or name
    links     Find dead links in Markdown documentation
    ignore    Generate or update a .gitignore file
    mig / migsafe   Catch dangerous SQL migrations before production (migsafe)

  EXAMPLES
    dx env --ci
    dx port 3000
    dx port --list
    dx links --root ./docs
    dx ignore --update
    dx mig --root ./migrations --ci

  Run "dx <command> --help" for command-specific options.`)
}

func run(args []string) int {
	if len(args) == 0 {
		printHelp()
		return 1
	}

	cmd, cmdArgs := args[0], args[1:]
	switch cmd {
	case "env":
		return envcheck.Run(cmdArgs)
	case "port":
		return portkill.Run(cmdArgs)
	case "links":
		return deadlinks.Run(cmdArgs)
	case "ignore":
		return gitignore.Run(cmdArgs)
	case "mig", "migsafe":
		return migsafe.Run(cmdArgs)
	case "--help", "-h", "help":
		printHelp()
		return 0
	default:
		fmt.Fprintf(os.Stderr, "❌ Unknown command: %s\n\n", cmd)
		printHelp()
		return 1
	}
}

func main() {
	os.Exit(run(os.Args[1:]))
}
