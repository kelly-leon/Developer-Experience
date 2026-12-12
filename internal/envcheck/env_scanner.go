package envcheck

import (
	"os"
	"path/filepath"
	"strings"
)

type Parser func(path, content string) []string

var skipDirs = map[string]bool{
	".git": true, "node_modules": true, "vendor": true,
	"dist": true, "build": true, ".next": true, "target": true,
}

var parsers = map[string]Parser{
	".js": jsParser, ".jsx": jsParser, ".mjs": jsParser, ".cjs": jsParser,
	".ts": tsParser, ".tsx": tsParser,
	".py": pyParser,
	".go": goParser,
	".rs": rustParser,
	".sh": shellParser, ".bash": shellParser,
	".yml": shellParser, ".yaml": shellParser,
}

func Scan(root string) ([]string, error) {
	seen := map[string]struct{}{}
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() {
			if skipDirs[info.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		ext := strings.ToLower(filepath.Ext(path))
		if info.Name() == "Dockerfile" {
			ext = ".sh"
		}
		p, ok := parsers[ext]
		if !ok || info.Size() > 1<<20 {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		for _, k := range p(path, string(data)) {
			seen[k] = struct{}{}
		}
		return nil
	})
	keys := make([]string, 0, len(seen))
	for k := range seen {
		keys = append(keys, k)
	}
	return keys, err
}
