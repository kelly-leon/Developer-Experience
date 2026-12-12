package gitignore

import (
	"os"
	"strings"
)

func fileExists(filename string) bool {
	info, err := os.Stat(filename)
	return err == nil && !info.IsDir()
}

func DetectStacks() []string {
	var stacks []string

	if fileExists("package.json") {
		stacks = append(stacks, "Node.js")
	}
	if fileExists("requirements.txt") || fileExists("pyproject.toml") || fileExists("Pipfile") {
		stacks = append(stacks, "Python")
	}
	if fileExists("go.mod") {
		stacks = append(stacks, "Go")
	}
	if fileExists("Cargo.toml") {
		stacks = append(stacks, "Rust")
	}

	environmentExists := fileExists(".env") || fileExists(".env.local")
	if !environmentExists {
		entries, err := os.ReadDir(".")
		if err == nil {
			for _, entry := range entries {
				if !entry.IsDir() && strings.HasPrefix(entry.Name(), ".env") {
					environmentExists = true
					break
				}
			}
		}
	}
	if environmentExists {
		stacks = append(stacks, "Environment")
	}

	return stacks
}
