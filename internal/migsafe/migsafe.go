package migsafe

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type Finding struct {
	File   string
	Line   int
	Rule   string
	Risk   string
	Detail string
	Fix    string
}

var rules = []struct {
	Pattern *regexp.Regexp
	Rule    string
	Risk    string
	Detail  string
	Fix     string
}{
	{
		regexp.MustCompile(`(?i)DROP\s+TABLE`),
		"DROP_TABLE", "HIGH",
		"Destructive: permanently removes table and data.",
		"Use 'ALTER TABLE ... RENAME TO ...' and clean up after verifying no references remain.",
	},
	{
		regexp.MustCompile(`(?i)DROP\s+COLUMN`),
		"DROP_COLUMN", "HIGH",
		"Destructive: permanently removes column and data.",
		"Deploy code that stops reading the column first, then drop it in a later migration.",
	},
	{
		regexp.MustCompile(`(?i)ADD\s+COLUMN\s+\S+\s+[^;]*NOT\s+NULL`),
		"ADD_NOT_NULL_NO_DEFAULT", "HIGH",
		"Adding a NOT NULL column without a DEFAULT requires a full table rewrite and lock.",
		"Add the column as nullable, backfill data in batches, then add the NOT NULL constraint.",
	},
	{
		regexp.MustCompile(`(?i)CREATE\s+(UNIQUE\s+)?INDEX\b`),
		"CREATE_INDEX_NO_CONCURRENTLY", "HIGH",
		"CREATE INDEX locks the table for writes for the duration of the build.",
		"Use 'CREATE INDEX CONCURRENTLY' (Postgres) or build index in a low-traffic window.",
	},
	{
		regexp.MustCompile(`(?i)RENAME\s+(TABLE|COLUMN)`),
		"RENAME_OBJECT", "HIGH",
		"Renames break deployed application code that references the old name.",
		"Use an expand-and-contract pattern: add new name, dual-write, migrate reads, then drop old.",
	},
	{
		regexp.MustCompile(`(?i)ALTER\s+COLUMN\s+\S+\s+TYPE`),
		"ALTER_COLUMN_TYPE", "HIGH",
		"Changing column type may rewrite the entire table and lock writes.",
		"Test on a replica first; consider adding a new column and migrating data in batches.",
	},
}

var (
	defaultClausePattern   = regexp.MustCompile(`(?i)\bDEFAULT\b`)
	concurrentIndexPattern = regexp.MustCompile(`(?i)CREATE\s+(UNIQUE\s+)?INDEX\s+CONCURRENTLY\b`)
)

func Run(args []string) int {
	flags := flag.NewFlagSet("mig", flag.ExitOnError)
	root := flags.String("root", ".", "Directory containing SQL migrations")
	ci := flags.Bool("ci", false, "Exit 1 if HIGH risk findings exist")
	flags.Parse(args)

	var findings []Finding
	err := filepath.Walk(*root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() || !strings.HasSuffix(strings.ToLower(info.Name()), ".sql") {
			return nil
		}

		file, err := os.Open(path)
		if err != nil {
			return fmt.Errorf("open %s: %w", path, err)
		}
		defer file.Close()

		scanner := bufio.NewScanner(file)
		lineNum := 0
		for scanner.Scan() {
			lineNum++
			line := scanner.Text()
			for _, rule := range rules {
				if !rule.Pattern.MatchString(line) {
					continue
				}
				if rule.Rule == "ADD_NOT_NULL_NO_DEFAULT" && defaultClausePattern.MatchString(line) {
					continue
				}
				if rule.Rule == "CREATE_INDEX_NO_CONCURRENTLY" && concurrentIndexPattern.MatchString(line) {
					continue
				}
				findings = append(findings, Finding{
					File:   path,
					Line:   lineNum,
					Rule:   rule.Rule,
					Risk:   rule.Risk,
					Detail: rule.Detail,
					Fix:    rule.Fix,
				})
			}
		}
		if err := scanner.Err(); err != nil {
			return fmt.Errorf("read %s: %w", path, err)
		}
		return nil
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Scan failed: %v\n", err)
		return 1
	}

	if len(findings) == 0 {
		fmt.Println("✅ No dangerous migration patterns found.")
		return 0
	}

	fmt.Printf("⚠️  Found %d potentially unsafe migration(s):\n\n", len(findings))
	highCount := 0
	for _, finding := range findings {
		if finding.Risk == "HIGH" {
			highCount++
		}
		fmt.Printf("  [%s] %s (line %d)\n", finding.Risk, finding.File, finding.Line)
		fmt.Printf("     Rule:   %s\n", finding.Rule)
		fmt.Printf("     Detail: %s\n", finding.Detail)
		fmt.Printf("     Fix:    %s\n\n", finding.Fix)
	}

	if *ci && highCount > 0 {
		return 1
	}
	return 0
}
