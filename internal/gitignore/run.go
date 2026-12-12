package gitignore

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
)

func Run(args []string) int {
	flags := flag.NewFlagSet("ignore", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	force := flags.Bool("force", false, "overwrite existing .gitignore")
	update := flags.Bool("update", false, "append missing rules to existing .gitignore")
	dryRun := flags.Bool("dry-run", false, "print output instead of writing to file")
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}

	_, statErr := os.Stat(".gitignore")
	exists := statErr == nil
	if statErr != nil && !errors.Is(statErr, os.ErrNotExist) {
		fmt.Fprintf(os.Stderr, "❌ Failed to check .gitignore: %v\n", statErr)
		return 1
	}
	if exists && !*force && !*update && !*dryRun {
		fmt.Fprintln(os.Stderr, "❌ .gitignore already exists. Use --update to append missing rules, or --force to overwrite.")
		return 1
	}

	stacks := DetectStacks()
	if len(stacks) == 0 {
		fmt.Println("⚠️  No specific tech stack detected. Generating generic .gitignore.")
	}
	newContent := BuildGitignore(stacks)

	if *dryRun {
		fmt.Println("--- DRY RUN OUTPUT ---")
		if exists && *update && !*force {
			existingContent, err := os.ReadFile(".gitignore")
			if err != nil {
				fmt.Fprintf(os.Stderr, "❌ Failed to read existing .gitignore: %v\n", err)
				return 1
			}
			appendContent, _ := missingRules(string(existingContent), newContent)
			fmt.Print(updatedContent(string(existingContent), appendContent))
			return 0
		}
		fmt.Println(newContent)
		return 0
	}

	if exists && *update && !*force {
		existingContent, err := os.ReadFile(".gitignore")
		if err != nil {
			fmt.Fprintf(os.Stderr, "❌ Failed to read existing .gitignore: %v\n", err)
			return 1
		}
		appendContent, rules := missingRules(string(existingContent), newContent)
		if len(rules) == 0 {
			fmt.Println("✅ Existing .gitignore is already up to date.")
			return 0
		}
		file, err := os.OpenFile(".gitignore", os.O_APPEND|os.O_WRONLY, 0644)
		if err != nil {
			fmt.Fprintf(os.Stderr, "❌ Failed to open .gitignore for appending: %v\n", err)
			return 1
		}
		_, writeErr := file.WriteString(appendContent)
		closeErr := file.Close()
		if writeErr != nil {
			fmt.Fprintf(os.Stderr, "❌ Failed to append to .gitignore: %v\n", writeErr)
			return 1
		}
		if closeErr != nil {
			fmt.Fprintf(os.Stderr, "❌ Failed to close .gitignore: %v\n", closeErr)
			return 1
		}
		fmt.Printf("✅ Appended %d missing rules to existing .gitignore.\n", len(rules))
		return 0
	}

	if err := os.WriteFile(".gitignore", []byte(newContent), 0644); err != nil {
		fmt.Fprintf(os.Stderr, "❌ Failed to write .gitignore: %v\n", err)
		return 1
	}
	fmt.Printf("✅ Generated new .gitignore for: %s\n", strings.Join(stacks, ", "))
	return 0
}

func missingRules(existingContent, newContent string) (string, []string) {
	existingRules := make(map[string]bool)
	for _, line := range strings.Split(existingContent, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			existingRules[line] = true
		}
	}

	var rules []string
	for _, line := range strings.Split(newContent, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || existingRules[line] {
			continue
		}
		existingRules[line] = true
		rules = append(rules, line)
	}
	if len(rules) == 0 {
		return "", nil
	}

	var appendContent strings.Builder
	if existingContent != "" && !strings.HasSuffix(existingContent, "\n") {
		appendContent.WriteByte('\n')
	}
	if existingContent != "" {
		appendContent.WriteByte('\n')
	}
	appendContent.WriteString("# Added by gitignore-gen\n")
	for _, rule := range rules {
		appendContent.WriteString(rule)
		appendContent.WriteByte('\n')
	}
	return appendContent.String(), rules
}

func updatedContent(existingContent, appendContent string) string {
	return existingContent + appendContent
}
