package deadlinks

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type Link struct {
	URL      string
	FilePath string
}

var urlRegex = regexp.MustCompile(`https?://[^\s\)\"]+`)

func ExtractLinks(root string) ([]Link, error) {
	seen := map[string]bool{}
	var links []Link

	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			if info != nil && (info.Name() == ".git" || info.Name() == "node_modules") {
				return filepath.SkipDir
			}
			return nil
		}

		if !strings.HasSuffix(strings.ToLower(info.Name()), ".md") {
			return nil
		}

		content, err := os.ReadFile(path)
		if err != nil {
			return nil
		}

		matches := urlRegex.FindAllString(string(content), -1)
		for _, url := range matches {
			// Clean trailing markdown characters
			url = strings.TrimRight(url, ").,")
			// Skip localhost and anchors
			if strings.Contains(url, "localhost") || strings.Contains(url, "127.0.0.1") {
				continue
			}
			if !seen[url] {
				seen[url] = true
				links = append(links, Link{URL: url, FilePath: path})
			}
		}
		return nil
	})

	return links, err
}
