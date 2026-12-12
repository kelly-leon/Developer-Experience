package envcheck

import "regexp"

var (
	jsDotRe     = regexp.MustCompile(`(?:process\.env|import\.meta\.env)\.([A-Za-z_][A-Za-z0-9_]*)`)
	jsBracketRe = regexp.MustCompile(`(?:process\.env|import\.meta\.env)\[\s*['"]([A-Za-z_][A-Za-z0-9_]*)['"]\s*\]`)
)

func jsParser(_ string, content string) []string {
	var out []string
	for _, m := range jsDotRe.FindAllStringSubmatch(content, -1) {
		out = append(out, m[1])
	}
	for _, m := range jsBracketRe.FindAllStringSubmatch(content, -1) {
		out = append(out, m[1])
	}
	return out
}

var tsParser = jsParser
