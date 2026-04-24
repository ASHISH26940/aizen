package cmd

import (
	"aizen/internal/utils"
	"fmt"

	"github.com/spf13/cobra"
)

var deployCmd = &cobra.Command{
	Use:   "deploy",
	Short: "Deploy applications",
	Run: func(cmd *cobra.Command, args []string) {
		runDeployInteractive()
	},
}

// 🧠 Entry point for deploy system
func runDeployInteractive() {
	for {
		fmt.Printf("\n%sDeploy Menu%s\n", utils.ColorCyan, utils.ColorReset)

		choice, err := utils.Select("What do you want to deploy?", []utils.SelectOption{
			{Label: "Preview (Cloudflare)", Value: "preview", Hint: "Static site preview"},
			{Label: "Back", Value: "back", Hint: "Return to main menu"},
		})

		if err != nil {
			utils.Error(err.Error())
			return
		}

		switch choice.Value {

		case "preview":
			previewCmd.Run(previewCmd, nil)

		case "back":
			return
		}
	}
}

// 🔧 Register command
func init() {
	rootCmd.AddCommand(deployCmd)
}
