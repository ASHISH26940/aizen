package tasks

import "strings"

var knownRoots = []string{
	"os",
	"dbms",
	"cn",
	"dsa",
}

func ExtractRoot(title string) string {
	title = strings.ToLower(strings.TrimSpace(title))

	var base string

	if strings.Contains(title, "/") {
		parts := strings.SplitN(title, "/", 2)
		base = strings.TrimSpace(parts[0])
	} else {
		base = title
	}

	for _, root := range knownRoots {
		if strings.Contains(base, root) {
			return root
		}
	}

	return base
}