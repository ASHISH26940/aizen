package cmd

import (
	"aizen/internal/ai"
	"aizen/internal/config"
	"fmt"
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

		// Call AI
		res, err := client.Ask(prompt)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		// Output response
		fmt.Println("\n> Aizen")
		fmt.Println(res)
	},
}

func init() {
	rootCmd.AddCommand(askCmd)
}