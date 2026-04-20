package cmd

import (
	"aizen/internal/ai"
	"aizen/internal/config"
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var askCmd = &cobra.Command{
	Use:   "ask [prompt]",
	Short: "Ask Aizen (AI)",
	Run: func(cmd *cobra.Command, args []string) {
		config.Load()
		client := ai.NewClient()

		// MODE 1: Single-shot command
		if len(args) > 0 {
			prompt := strings.Join(args, " ")
			fmt.Println("\n> Aizen:")
			client.AskLocal(prompt)
			return
		}

		// MODE 2: Interactive Session
		fmt.Println("\nEnter conversation mode (exit or :q)\n")
		scanner := bufio.NewScanner(os.Stdin)

		for {
			fmt.Print("Master: ")
			if !scanner.Scan() {
				break
			}

			input := strings.TrimSpace(scanner.Text())
			if input == "" {
				continue
			}
			if input == "exit" || input == ":q" {
				break
			}

			fmt.Println("\n> Aizen:")
			
			// Let the client handle context, streaming, and saving memory
			_, err := client.AskLocal(input)
			if err != nil {
				fmt.Println("\nLocal model failed:", err)
			}
			fmt.Println()
		}

		fmt.Println("\nExiting conversation...\n")
	},
}

func init() {
	rootCmd.AddCommand(askCmd)
}