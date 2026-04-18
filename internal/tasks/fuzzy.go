package tasks

import (
	"strings"

	"github.com/agnivade/levenshtein"
)

var knownRoots = []string{
	"os",
	"dbms",
	"cn",
	"dsa",
}

func ExtractRoot(title string) string {
	title = strings.ToLower(strings.TrimSpace(title))

	var base string

	// Split first
	if strings.Contains(title, "/") {
		parts := strings.SplitN(title, "/", 2)
		base = strings.TrimSpace(parts[0])
	} else {
		base = title
	}

	// Tokenize base
	words := strings.Fields(base)

	bestMatch := ""
	bestScore := 999

	for _, w := range words {
		for _, root := range knownRoots {
			dist := levenshtein.ComputeDistance(w, root)

			if dist < bestScore {
				bestScore = dist
				bestMatch = root
			}
		}
	}

	if bestScore <= 2 {
		return bestMatch
	}

	return base
}