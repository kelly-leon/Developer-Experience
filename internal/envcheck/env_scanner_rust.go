package envcheck

import "regexp"

var rustRe = regexp.MustCompile(`(?:std::)?env::var(?:_os)?\(\s*"([A-Za-z_][A-Za-z0-9_]*)"`)

func rustParser(_ string, content string) []string {
	var out []string
	for _, m := range rustRe.FindAllStringSubmatch(content, -1) {
		out = append(out, m[1])
	}
	return out
}
