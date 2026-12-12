package envcheck

import "regexp"

var goRe = regexp.MustCompile(`os\.(?:Getenv|LookupEnv)\(\s*"([A-Za-z_][A-Za-z0-9_]*)"`)

func goParser(_ string, content string) []string {
	var out []string
	for _, m := range goRe.FindAllStringSubmatch(content, -1) {
		out = append(out, m[1])
	}
	return out
}
