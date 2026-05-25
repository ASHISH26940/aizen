package cmd

import (
	"aizen/internal/config"
	"aizen/internal/deploy"
	"aizen/internal/deploy/dokploy"
	"aizen/internal/utils"
	"context"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

var deployCmd = &cobra.Command{
	Use:   "deploy",
	Short: "Deploy applications",
	Run: func(cmd *cobra.Command, args []string) {
		runDeployInteractive()
	},
}

func runDeployInteractive() {
	client, err := dokploy.NewClient(config.App.DokployURL)
	if err != nil {
		utils.Error(err.Error())
		return
	}

	ctx := context.Background()

	if err := ensureDokployAuth(client, ctx); err != nil {
		utils.Error(err.Error())
		return
	}

	for {
		fmt.Printf("\n%sDeploy Menu%s\n", utils.ColorCyan, utils.ColorReset)

		choice, err := utils.Select("What do you want to deploy?", []utils.SelectOption{
			{Label: "Preview", Value: "preview", Hint: "Static site preview (webpreview)"},
			{Label: "Production (Dokploy)", Value: "prod", Hint: "Full app deployment"},
			{Label: "Back", Value: "back", Hint: "Return to main menu"},
		})

		if err != nil {
			utils.Error(err.Error())
			return
		}

		switch choice.Value {

		case "preview":
			previewCmd.Run(previewCmd, nil)

		case "prod":
			runProductionDeploy(ctx, client)

		case "back":
			return
		}
	}
}

func ensureDokployAuth(client *dokploy.Client, ctx context.Context) error {
	authenticated, err := client.CheckAuth(ctx)
	if err != nil {
		return err
	}

	if authenticated {
		return nil
	}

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

func runProductionDeploy(ctx context.Context, client *dokploy.Client) {
	fmt.Println()

	sourceType, err := utils.Select("Deploy source", []utils.SelectOption{
		{Label: "GitHub", Value: "github", Hint: "Build from a GitHub repository"},
		{Label: "Drop (Go binary)", Value: "drop", Hint: "Upload a compiled Go binary"},
	})
	if err != nil {
		utils.Error(err.Error())
		return
	}

	input := deploy.DeployInput{
		SourceType: sourceType.Value,
		TriggerType: "push",
		BuildType: "nixpacks",
		Branch: "main",
		BuildPath: "/",
	}

	name, err := utils.PromptLine("Application name")
	if err != nil {
		utils.Error(err.Error())
		return
	}
	input.Name = strings.TrimSpace(name)
	if input.Name == "" {
		utils.Error("Application name is required")
		return
	}
	input.AppName = strings.ToLower(strings.ReplaceAll(input.Name, " ", "-"))

	envs, err := client.ListEnvironments(ctx)
	if err != nil {
		utils.Error(fmt.Sprintf("Failed to list environments: %v", err))
		return
	}
	var envOptions []utils.SelectOption
	for _, e := range envs {
		envOptions = append(envOptions, utils.SelectOption{
			Label: e.Name,
			Value: e.EnvironmentID,
			Hint:  e.Description,
		})
	}
	if len(envOptions) == 0 {
		utils.Error("No environments found in Dokploy")
		return
	}
	envChoice, err := utils.Select("Environment", envOptions)
	if err != nil {
		utils.Error(err.Error())
		return
	}
	input.EnvironmentID = envChoice.Value

	if sourceType.Value == "github" {
		providers, err := client.ListGitProviders(ctx)
		if err != nil {
			utils.Error(fmt.Sprintf("Failed to list git providers: %v", err))
			return
		}
		var providerOptions []utils.SelectOption
		for _, p := range providers {
			providerOptions = append(providerOptions, utils.SelectOption{
				Label: p.Name,
				Value: p.ProviderID(),
				Hint:  p.ProviderType,
			})
		}
		if len(providerOptions) == 0 {
			utils.Error("No git providers found in Dokploy")
			return
		}
		providerChoice, err := utils.Select("Git provider", providerOptions)
		if err != nil {
			utils.Error(err.Error())
			return
		}
		input.GitProviderID = providerChoice.Value

		owner, err := utils.PromptLine("Repository owner")
		if err != nil {
			utils.Error(err.Error())
			return
		}
		input.RepoOwner = strings.TrimSpace(owner)

		repo, err := utils.PromptLine("Repository name")
		if err != nil {
			utils.Error(err.Error())
			return
		}
		input.RepoName = strings.TrimSpace(repo)

		branch, err := utils.PromptLine("Branch")
		if err != nil {
			utils.Error(err.Error())
			return
		}
		if strings.TrimSpace(branch) != "" {
			input.Branch = strings.TrimSpace(branch)
		}

		buildPath, err := utils.PromptLine("Build path")
		if err != nil {
			utils.Error(err.Error())
			return
		}
		if strings.TrimSpace(buildPath) != "" {
			input.BuildPath = strings.TrimSpace(buildPath)
		}
	} else {
		dir, err := utils.PromptLine("Project directory")
		if err != nil {
			utils.Error(err.Error())
			return
		}
		input.ProjectDir = strings.TrimSpace(dir)

		entry, err := utils.PromptLine("Go entrypoint directory")
		if err != nil {
			utils.Error(err.Error())
			return
		}
		input.EntrypointDir = strings.TrimSpace(entry)

		buildType, err := utils.Select("Build type", []utils.SelectOption{
			{Label: "nixpacks", Value: "nixpacks", Hint: "Auto-detect build"},
			{Label: "dockerfile", Value: "dockerfile", Hint: "Use Dockerfile"},
		})
		if err != nil {
			utils.Error(err.Error())
			return
		}
		input.BuildType = buildType.Value
	}

	fmt.Printf("\n%sDeploying %s...%s\n", utils.ColorDim, input.Name, utils.ColorReset)

	svc := deploy.NewService(map[string]deploy.Target{
		"dokploy": deploy.NewDokployTarget(client),
	})

	result, err := svc.Deploy(ctx, "dokploy", input)
	if err != nil {
		utils.Error(fmt.Sprintf("Deployment failed: %v", err))
		return
	}

	utils.Success(fmt.Sprintf("Deployment started: %s", input.Name))
	if result.URL != "" {
		fmt.Printf("  URL: %s\n", result.URL)
	}
	if result.ApplicationID != "" {
		fmt.Printf("  App ID: %s\n", result.ApplicationID)
	}
	if result.Duration > 0 {
		fmt.Printf("  Duration: %s\n", result.Duration)
	}
	fmt.Printf("  Status: %s\n", result.Status)
	if result.Message != "" {
		fmt.Printf("  %s\n", result.Message)
	}
}

func init() {
	rootCmd.AddCommand(deployCmd)
}
