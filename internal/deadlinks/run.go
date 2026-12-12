package deadlinks

import (
	"flag"
	"fmt"
	"os"
)

func Run(args []string) int {
	flags := flag.NewFlagSet("links", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	root := flags.String("root", ".", "root directory to scan")
	ci := flags.Bool("ci", false, "exit with code 1 if dead links are found")
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}

	fmt.Printf("🔍 Scanning for markdown files in %s...\n", *root)
	links, err := ExtractLinks(*root)
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ Scan failed: %v\n", err)
		return 1
	}
	if len(links) == 0 {
		fmt.Println("✅ No URLs found.")
		return 0
	}

	fmt.Printf("🔗 Found %d unique URLs. Checking...\n\n", len(links))
	deadLinks := CheckLinks(links, 10, 10)
	Print(deadLinks)
	if *ci && len(deadLinks) > 0 {
		return 1
	}
	return 0
}
