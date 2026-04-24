package deploy

import (
	"aizen/internal/deploy/dokploy"
	"context"
	"fmt"
	"strings"
	"time"
)

// =========================
// 🧠 SERVICE (ORCHESTRATOR)
// =========================

type Service struct {
	targets map[string]Target
}

func NewService(targets map[string]Target) *Service {
	return &Service{
		targets: targets,
	}
}

func (s *Service) Deploy(ctx context.Context, target string, input DeployInput) (*DeployResult, error) {
	t, ok := s.targets[target]
	if !ok {
		return nil, fmt.Errorf("unknown deployment target: %s", target)
	}

	start := time.Now()

	result, err := t.Deploy(ctx, input)
	if err != nil {
		return nil, err
	}

	result.Target = target
	result.Duration = time.Since(start)

	return result, nil
}

// =========================
// ☁️ DOKPLOY TARGET
// =========================

type DokployTarget struct {
	Client *dokploy.Client
}

func NewDokployTarget(client *dokploy.Client) *DokployTarget {
	return &DokployTarget{
		Client: client,
	}
}

func (d *DokployTarget) Deploy(ctx context.Context, input DeployInput) (*DeployResult, error) {
	if err := validateDeployInput(input); err != nil {
		return nil, err
	}

	description := strings.TrimSpace(input.Description)
	createReq := dokploy.CreateApplicationRequest{
		Name:          input.Name,
		AppName:       input.AppName,
		EnvironmentID: input.EnvironmentID,
		ServerID:      nil,
	}
	if description != "" {
		createReq.Description = &description
	}

	if err := d.Client.CreateApplication(ctx, createReq); err != nil {
		return nil, err
	}

	app, err := d.Client.FindApplicationByAppName(ctx, input.AppName, input.EnvironmentID)
	if err != nil {
		return nil, err
	}

	switch input.SourceType {
	case "github":
		if err := d.Client.SaveGithubProvider(ctx, dokploy.SaveGithubProviderRequest{
			ApplicationID:    app.ApplicationID,
			Repository:       input.RepoName,
			Branch:           input.Branch,
			Owner:            input.RepoOwner,
			BuildPath:        input.BuildPath,
			GithubID:         input.GitProviderID,
			TriggerType:      input.TriggerType,
			EnableSubmodules: false,
		}); err != nil {
			return nil, err
		}
	case "drop":
	default:
		return nil, fmt.Errorf("unsupported deploy source type: %s", input.SourceType)
	}

	buildTypeReq := dokploy.SaveBuildTypeRequest{
		ApplicationID:     app.ApplicationID,
		BuildType:         input.BuildType,
		Dockerfile:        nil,
		DockerContextPath: nil,
		DockerBuildStage:  nil,
		HerokuVersion:     nil,
		RailpackVersion:   nil,
	}
	if input.SourceType == "drop" && input.BuildType == "dockerfile" {
		dockerfile := "Dockerfile"
		contextPath := "."
		buildTypeReq.Dockerfile = &dockerfile
		buildTypeReq.DockerContextPath = &contextPath
	}

	if err := d.Client.SaveBuildType(ctx, buildTypeReq); err != nil {
		return nil, err
	}

	if err := d.Client.SaveEnvironment(ctx, dokploy.SaveEnvironmentRequest{
		ApplicationID: app.ApplicationID,
		Env:           dokploy.FormatEnvMap(input.Env),
		BuildArgs:     nil,
		BuildSecrets:  nil,
		CreateEnvFile: true,
	}); err != nil {
		return nil, err
	}

	if input.SourceType == "drop" {
		zipPath, err := BuildGoDropBundle(input.ProjectDir, input.EntrypointDir, input.AppName)
		if err != nil {
			return nil, err
		}

		if err := d.Client.DropDeployment(ctx, app.ApplicationID, zipPath, "."); err != nil {
			return nil, err
		}
	} else {
		if err := d.Client.StartApplication(ctx, dokploy.StartApplicationRequest{
			ApplicationID: app.ApplicationID,
		}); err != nil {
			return nil, err
		}
	}

	details, err := d.Client.GetApplication(ctx, app.ApplicationID)
	if err != nil {
		return &DeployResult{
			ApplicationID: app.ApplicationID,
			Status:        "started",
			Message:       "Deployment started, but application details could not be fetched yet.",
		}, nil
	}

	result := &DeployResult{
		ApplicationID: app.ApplicationID,
		Status:        "started",
		Message:       "Deployment started successfully.",
	}

	if details.ApplicationURL != "" {
		result.URL = details.ApplicationURL
	} else if details.URL != "" {
		result.URL = details.URL
	}

	return result, nil
}

func validateDeployInput(input DeployInput) error {
	if strings.TrimSpace(input.Name) == "" {
		return fmt.Errorf("application name is required")
	}
	if strings.TrimSpace(input.AppName) == "" {
		return fmt.Errorf("application slug is required")
	}
	if strings.TrimSpace(input.EnvironmentID) == "" {
		return fmt.Errorf("environment is required")
	}
	if strings.TrimSpace(input.BuildType) == "" {
		return fmt.Errorf("build type is required")
	}

	switch strings.TrimSpace(input.SourceType) {
	case "github":
		if strings.TrimSpace(input.GitProviderID) == "" {
			return fmt.Errorf("git provider is required")
		}
		if strings.TrimSpace(input.RepoOwner) == "" {
			return fmt.Errorf("repository owner is required")
		}
		if strings.TrimSpace(input.RepoName) == "" {
			return fmt.Errorf("repository name is required")
		}
		if strings.TrimSpace(input.Branch) == "" {
			return fmt.Errorf("branch is required")
		}
		if strings.TrimSpace(input.BuildPath) == "" {
			return fmt.Errorf("build path is required")
		}
		if strings.TrimSpace(input.TriggerType) == "" {
			return fmt.Errorf("trigger type is required")
		}
	case "drop":
		if strings.TrimSpace(input.ProjectDir) == "" {
			return fmt.Errorf("project directory is required")
		}
		if strings.TrimSpace(input.EntrypointDir) == "" {
			return fmt.Errorf("go entrypoint directory is required")
		}
	default:
		return fmt.Errorf("unsupported deploy source type: %s", input.SourceType)
	}

	return nil
}
