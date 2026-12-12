package envcheck

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

func Run(args []string) int {
	flags := flag.NewFlagSet("env", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	root := flags.String("root", ".", "project root to scan")
	example := flags.String("example", ".env.example", "example env file")
	real := flags.String("env", ".env", "real env file (optional)")
	ci := flags.Bool("ci", false, "exit non-zero on drift")
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}

	exampleKeys, err := Parse(filepath.Join(*root, *example))
	if err != nil {
		fmt.Fprintf(os.Stderr, "envcheck: cannot read %s: %v\n", *example, err)
		return 1
	}

	codeKeys, err := Scan(*root)
	if err != nil {
		fmt.Fprintf(os.Stderr, "envcheck: scan failed: %v\n", err)
		return 1
	}

	codeSet := make(map[string]struct{}, len(codeKeys))
	for _, key := range codeKeys {
		codeSet[key] = struct{}{}
	}

	var missing, unused []string
	for key := range codeSet {
		if _, ok := exampleKeys[key]; !ok {
			missing = append(missing, key)
		}
	}
	for key := range exampleKeys {
		if _, ok := codeSet[key]; !ok {
			unused = append(unused, key)
		}
	}

	var undocumented []string
	realPath := filepath.Join(*root, *real)
	if _, err := os.Stat(realPath); err == nil {
		if realKeys, err := Parse(realPath); err == nil {
			for key := range realKeys {
				if _, ok := exampleKeys[key]; !ok {
					undocumented = append(undocumented, key)
				}
			}
		}
	}

	Print(missing, unused, undocumented)
	if *ci && (len(missing) > 0 || len(undocumented) > 0) {
		return 1
	}
	return 0
}
