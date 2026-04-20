package ai

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const memoryBasePath = "/home/lockhead/Documents/memory-store/aizen"

func GetTodayFile() string {
	filename := time.Now().Format("2006-01-02") + ".md"
	fullPath := filepath.Join(memoryBasePath, filename)

	_ = os.MkdirAll(memoryBasePath, os.ModePerm)

	if _, err := os.Stat(fullPath); os.IsNotExist(err) {
		f, _ := os.Create(fullPath)
		f.Close()
	}

	return fullPath
}

// Capitalized to export to cmd package
func ReadContext(limit int) string {
	path := GetTodayFile()

	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}

	lines := strings.Split(string(data), "\n")
	var filtered []string

	// FIX: Smart parsing. Only extract actual conversation lines.
	// This ignores markdown headers, blank lines, and corrupted system prompts.
	for _, l := range lines {
		l = strings.TrimSpace(l)
		if strings.HasPrefix(l, "Master:") {
			filtered = append(filtered, l)
		} else if strings.HasPrefix(l, "Aizen:") {
			filtered = append(filtered, l)
		}
	}

	// Keep last N conversational lines
	if len(filtered) > limit {
		filtered = filtered[len(filtered)-limit:]
	}

	return strings.Join(filtered, "\n")
}

// Capitalized to export to cmd package
func AppendMemory(user, response string) {
	path := GetTodayFile()

	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return
	}
	defer f.Close()

	// Using standard "Master:" and "Aizen:" labels so ReadContext can find them easily
	entry := fmt.Sprintf(
		"\n## %s\n\nMaster: %s\nAizen: %s\n",
		time.Now().Format("15:04"),
		user,
		response,
	)

	f.WriteString(entry)
}