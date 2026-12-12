package gitignore

import "strings"

var stackTemplates = map[string]string{
	"Node.js": `# Node.js
node_modules/
npm-debug.log
yarn-error.log
.pnpm-debug.log
dist/
.next/
out/
`,
	"Python": `# Python
__pycache__/
*.py[cod]
*$py.class
.venv/
venv/
env/
.pytest_cache/
.coverage
`,
	"Go": `# Go
*.exe
*.exe~
*.dll
*.so
*.dylib
*.test
*.out
go.work
`,
	"Rust": `# Rust
/target/
**/*.rs.bk
`,
	"Environment": `# Environment
.env
.env.local
.env.*.local
`,
}

var baseTemplate = `# OS Generated
.DS_Store
.DS_Store?
._*
.Spotlight-V100
.Trashes
ehthumbs.db
Thumbs.db

# IDEs and Editors
.idea/
.vscode/
*.swp
*.swo
`

func BuildGitignore(stacks []string) string {
	var sb strings.Builder

	sb.WriteString(baseTemplate)
	sb.WriteString("\n")

	for _, stack := range stacks {
		if tpl, ok := stackTemplates[stack]; ok {
			sb.WriteString(tpl)
			sb.WriteString("\n")
		}
	}

	// Fallback if nothing detected
	if len(stacks) == 0 {
		sb.WriteString("# Generic Build Outputs\nbuild/\ndist/\n*.log\n")
	}

	// Deduplicate empty lines (simple approach)
	lines := strings.Split(sb.String(), "\n")
	seen := make(map[string]bool)
	var result []string
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" && seen[trimmed] {
			continue
		}
		if trimmed != "" {
			seen[trimmed] = true
		}
		result = append(result, line)
	}

	return strings.Join(result, "\n")
}
