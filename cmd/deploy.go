package cmd

import (
	"aizen/internal/config"
	"aizen/internal/deploy/dokploy"
	"aizen/internal/utils"
	"context"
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
	client, err := dokploy.NewClient(config.App.DockployUrl)
	if err != nil {
		utils.Error(err.Error())
		return
	}

	ctx := context.Background()

	// 🔐 Ensure authentication before anything
	if err := ensureAuth(client, ctx); err != nil {
		utils.Error(err.Error())
		return
	}

	for {
		fmt.Printf("\n%sDeploy Menu%s\n", utils.ColorCyan, utils.ColorReset)

		choice, err := utils.Select("What do you want to deploy?", []utils.SelectOption{
			{Label: "Preview (Cloudflare)", Value: "preview", Hint: "Static site preview"},
			{Label: "Production (Dokploy)", Value: "prod", Hint: "Full app deployment"},
			{Label: "Back", Value: "back", Hint: "Return to main menu"},
		})

		if err != nil {
			utils.Error(err.Error())
			return
		}

		switch choice.Value {

		case "preview":
			// ⚡ Preview is separate system (no dokploy involvement)
			previewCmd.Run(previewCmd, nil)

		case "prod":
			runProductionDeploy(client, ctx)

		case "back":
			return
		}
	}
}

// 🔐 Authentication gate
func ensureAuth(client *dokploy.Client, ctx context.Context) error {
	authenticated, err := client.CheckAuth(ctx)
	if err != nil {
		return err
	}

	if authenticated {
		return nil
	}

	utils.Info("Not authenticated. Please login.")

	email, err := utils.PromptLine("Email")
	if err != nil {
		return err
	}

	password, err := utils.PromptPassword("Password")
	if err != nil {
		return err
	}

	if err := client.Login(ctx, email, password); err != nil {
		return err
	}

	utils.Success("Login successful")
	return nil
}

// 🚀 Production deployment (placeholder → will connect to deploy service)
func runProductionDeploy(client *dokploy.Client, ctx context.Context) {
	fmt.Println("\n🚀 Starting production deployment...\n")

	// TODO: integrate internal/deploy/service.go here
	// Example future flow:
	// input := deploy.DeployInput{...}
	// result, err := deployService.Deploy(ctx, "dokploy", input)

	fmt.Println("Production deployment not implemented yet.")
}

// 🔧 Register command
func init() {
	rootCmd.AddCommand(deployCmd)
}
