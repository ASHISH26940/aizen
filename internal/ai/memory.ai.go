package ai

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func getSessionFile() string {
	basePath := "/home/kai/Documents/notes/dystopia/conversations"

	_ = os.MkdirAll(basePath, os.ModePerm)

	filename := time.Now().Format("2006-01-02") + ".md"
	return filepath.Join(basePath, filename)
}

func appendConversation(userInput, response string) error {
	file := getSessionFile()

	f, err := os.OpenFile(file, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	entry := fmt.Sprintf(
		"\nUser: %s\nAssistant: %s\n",
		userInput,
		response,
	)

	_, err = f.WriteString(entry)
	return err
}

func getRecentContext() string {
	file := getSessionFile()

	data, err := os.ReadFile(file)
	if err != nil {
		return ""
	}

	lines := strings.Split(string(data), "\n")

	// keep last ~40 lines (clean boundary)
	if len(lines) > 40 {
		lines = lines[len(lines)-40:]
	}

	return strings.Join(lines, "\n")
}