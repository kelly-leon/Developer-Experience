package envcheck

import "regexp"

var shellRe = regexp.MustCompile(`\$\{?([A-Z_][A-Z0-9_]*)\}?`)

var skipShell = map[string]bool{
	"PATH": true, "HOME": true, "PWD": true, "USER": true, "SHELL": true,
	"IFS": true, "RANDOM": true, "SECONDS": true, "UID": true, "EUID": true,
	"HOSTNAME": true, "LANG": true, "LC_ALL": true, "TERM": true,
}

func shellParser(_ string, content string) []string {
	var out []string
	for _, m := range shellRe.FindAllStringSubmatch(content, -1) {
		if !skipShell[m[1]] {
			out = append(out, m[1])
		}
	}
	return out
}
