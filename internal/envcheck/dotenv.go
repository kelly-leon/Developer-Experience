package envcheck

import (
	"bufio"
	"os"
	"strings"
)

func Parse(path string) (map[string]struct{}, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	out := map[string]struct{}{}
	s := bufio.NewScanner(f)
	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		line = strings.TrimPrefix(line, "\ufeff")
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		if i := strings.Index(line, "="); i > 0 {
			if key := strings.TrimSpace(line[:i]); key != "" {
				out[key] = struct{}{}
			}
		}
	}
	return out, s.Err()
}
