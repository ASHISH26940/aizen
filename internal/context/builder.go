package context

import "strings"

type FileContent struct{
	Path string
	Content string
}

func BuildContext(files []FileContent,query string)string{
	var b strings.Builder
	b.WriteString("You are analyzing a codebase.\n")
	b.WriteString("Answer based ONLY on provided context.\n\n")

	for _, f := range files {
		b.WriteString("FILE: " + f.Path + "\n")
		b.WriteString("```\n")

		if len(f.Content) > 3000 {
			b.WriteString(f.Content[:3000])
			b.WriteString("\n...truncated...\n")
		} else {
			b.WriteString(f.Content)
		}

		b.WriteString("\n```\n\n")
	}

	b.WriteString("USER QUESTION:\n" + query)

	return b.String()
}