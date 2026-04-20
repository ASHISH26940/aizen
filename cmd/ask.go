package cmd

import (
	"aizen/internal/ai"
	"aizen/internal/config"
	"aizen/internal/utils"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

var askCmd = &cobra.Command{
	Use:   "ask",
	Short: "Ask Aizen (AI)",
	Run: func(cmd *cobra.Command, args []string) {

		if len(args) == 0 {
			fmt.Println("Provide a prompt")
			return
		}

		// Join full prompt
		prompt := strings.Join(args, " ")

		// Ensure config is loaded
		config.Load()

		// Create AI client
		client := ai.NewClient()

		basePath := "/home/kai/Documents/notes/dystopia"
		sessionPath:=filepath.Join(basePath,"sessions")
		os.MkdirAll(sessionPath,os.ModePerm)

		sessionFile:=filepath.Join(sessionPath,utils.Today()+"-chat.md")
		context:=loadRecentContext(sessionFile,20)

		system := `You are Aizen.

					You are in a continuous conversation with the user (called Master).

					You ARE given past conversation history below.
					You MUST use it.

					If asked about past messages:
					- answer using history
					- NEVER say you lack memory
					- NEVER ask to repeat

					Be concise. No emojis.`
		fullPrompt := system +
					"\n\nConversation:\n" +
					context +
					"\n\nMaster: " + prompt +
					"\nAizen:"

		// Call AI
		res, err := client.AskLocal(fullPrompt)
		if err != nil {
			fmt.Println("Local model failed:", err)

			// Optional: allow manual override later
			fmt.Println("Hint: use --cloud if you want higher quality")
			return
		}

		// Output response
		fmt.Println("\n> Aizen")
		fmt.Println(res)

		f, err := os.OpenFile(sessionFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err == nil {
			defer f.Close()

			entry := fmt.Sprintf(
				"\n### %s\n\n**You:** %s\n\n**Aizen:** %s\n",
				utils.Now(),
				prompt,
				res,
			)

			f.WriteString(entry)
		}
	},
}

func loadRecentContext(path string, limit int) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}

	lines := strings.Split(string(data), "\n")
	var filtered []string

	for _, l := range lines {
		l = strings.TrimSpace(l)

		if strings.HasPrefix(l, "**You:**") {
			filtered = append(filtered, "Master:"+strings.TrimPrefix(l, "**You:**"))
		} else if strings.HasPrefix(l, "**Aizen:**") {
			filtered = append(filtered, "Aizen:"+strings.TrimPrefix(l, "**Aizen:**"))
		}
	}

	if len(filtered) > limit {
		filtered = filtered[len(filtered)-limit:]
	}

	return strings.Join(filtered, "\n")
}

func init() {
	rootCmd.AddCommand(askCmd)
}