package portkill

import (
	"flag"
	"fmt"
	"os"
	"strconv"
)

func Run(args []string) int {
	flags := flag.NewFlagSet("port", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	list := flags.Bool("list", false, "list all active listening ports")
	pid := flags.Int("pid", 0, "kill a process by PID")
	name := flags.String("name", "", "kill processes by name")
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}

	actions := 0
	if *list {
		actions++
	}
	if *pid != 0 {
		actions++
	}
	if *name != "" {
		actions++
	}
	if flags.NArg() > 0 {
		actions++
	}
	if actions != 1 {
		fmt.Fprintln(os.Stderr, "Usage: dx port <port> | --list | --pid <pid> | --name <name>")
		return 2
	}

	if *list {
		if err := ListPorts(); err != nil {
			fmt.Fprintf(os.Stderr, "❌ %v\n", err)
			return 1
		}
		return 0
	}
	if *pid != 0 {
		if *pid < 1 {
			fmt.Fprintln(os.Stderr, "❌ PID must be a positive integer")
			return 2
		}
		if err := KillPID(*pid); err != nil {
			fmt.Fprintf(os.Stderr, "❌ %v\n", err)
			return 1
		}
		fmt.Printf("✅ Killed process with PID %d\n", *pid)
		return 0
	}
	if *name != "" {
		if err := KillName(*name); err != nil {
			fmt.Fprintf(os.Stderr, "❌ %v\n", err)
			return 1
		}
		fmt.Printf("✅ Killed process(es) named %s\n", *name)
		return 0
	}

	port, err := strconv.Atoi(flags.Arg(0))
	if err != nil || port < 1 || port > 65535 {
		fmt.Fprintf(os.Stderr, "❌ Invalid port: %s\n", flags.Arg(0))
		return 2
	}
	fmt.Printf("🔍 Searching for process on port %d...\n", port)
	if err := KillPort(port); err != nil {
		fmt.Fprintf(os.Stderr, "❌ %v\n", err)
		return 1
	}
	return 0
}
