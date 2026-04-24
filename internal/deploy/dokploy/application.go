package dokploy

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type GitProvider struct {
	GitProviderID string `json:"gitProviderId"`
	Name          string `json:"name"`
	ProviderType  string `json:"providerType"`
	Github        *struct {
		GithubID string `json:"githubId"`
	} `json:"github"`
}

type Environment struct {
	EnvironmentID string `json:"environmentId"`
	Name          string `json:"name"`
	Description   string `json:"description"`
	ProjectID     string `json:"projectId"`
	IsDefault     bool   `json:"isDefault"`
}

type CreateApplicationRequest struct {
	Name          string  `json:"name"`
	AppName       string  `json:"appName,omitempty"`
	Description   *string `json:"description"`
	EnvironmentID string  `json:"environmentId"`
	ServerID      *string `json:"serverId"`
}

type SaveGithubProviderRequest struct {
	ApplicationID    string   `json:"applicationId"`
	Repository       string   `json:"repository"`
	Branch           string   `json:"branch"`
	Owner            string   `json:"owner"`
	BuildPath        string   `json:"buildPath"`
	GithubID         string   `json:"githubId"`
	TriggerType      string   `json:"triggerType"`
	EnableSubmodules bool     `json:"enableSubmodules"`
	WatchPaths       []string `json:"watchPaths,omitempty"`
}

type SaveBuildTypeRequest struct {
	ApplicationID     string  `json:"applicationId"`
	BuildType         string  `json:"buildType"`
	Dockerfile        *string `json:"dockerfile"`
	DockerContextPath *string `json:"dockerContextPath"`
	DockerBuildStage  *string `json:"dockerBuildStage"`
	HerokuVersion     *string `json:"herokuVersion"`
	RailpackVersion   *string `json:"railpackVersion"`
}

type SaveEnvironmentRequest struct {
	ApplicationID string  `json:"applicationId"`
	Env           *string `json:"env"`
	BuildArgs     *string `json:"buildArgs"`
	BuildSecrets  *string `json:"buildSecrets"`
	CreateEnvFile bool    `json:"createEnvFile"`
}

type StartApplicationRequest struct {
	ApplicationID string `json:"applicationId"`
}

type searchResponse[T any] struct {
	Items []T `json:"items"`
	Total int `json:"total"`
}

type applicationSummary struct {
	ApplicationID string `json:"applicationId"`
	Name          string `json:"name"`
	AppName       string `json:"appName"`
	EnvironmentID string `json:"environmentId"`
}

type applicationDetails struct {
	ApplicationID  string `json:"applicationId"`
	Name           string `json:"name"`
	AppName        string `json:"appName"`
	EnvironmentID  string `json:"environmentId"`
	ApplicationURL string `json:"applicationUrl"`
	URL            string `json:"url"`
}

func (c *Client) ListGitProviders(ctx context.Context) ([]GitProvider, error) {
	var providers []GitProvider
	if err := c.Get(ctx, "/gitProvider.getAll", &providers); err != nil {
		return nil, err
	}

	sort.Slice(providers, func(i, j int) bool {
		return strings.ToLower(providers[i].Name) < strings.ToLower(providers[j].Name)
	})

	return providers, nil
}

func (p GitProvider) ProviderID() string {
	if p.ProviderType == "github" && p.Github != nil && strings.TrimSpace(p.Github.GithubID) != "" {
		return p.Github.GithubID
	}

	return p.GitProviderID
}

func (c *Client) ListEnvironments(ctx context.Context) ([]Environment, error) {
	var resp searchResponse[Environment]
	if err := c.Get(ctx, "/environment.search?limit=100", &resp); err != nil {
		return nil, err
	}

	sort.Slice(resp.Items, func(i, j int) bool {
		if resp.Items[i].IsDefault != resp.Items[j].IsDefault {
			return resp.Items[i].IsDefault
		}

		return strings.ToLower(resp.Items[i].Name) < strings.ToLower(resp.Items[j].Name)
	})

	return resp.Items, nil
}

func (c *Client) CreateApplication(ctx context.Context, req CreateApplicationRequest) error {
	return c.Post(ctx, "/application.create", req, nil)
}

func (c *Client) FindApplicationByAppName(ctx context.Context, appName, environmentID string) (*applicationSummary, error) {
	searches := []string{
		fmt.Sprintf(
			"/application.search?appName=%s&environmentId=%s&limit=20",
			url.QueryEscape(appName),
			url.QueryEscape(environmentID),
		),
		fmt.Sprintf(
			"/application.search?name=%s&environmentId=%s&limit=20",
			url.QueryEscape(appName),
			url.QueryEscape(environmentID),
		),
		fmt.Sprintf(
			"/application.search?q=%s&environmentId=%s&limit=20",
			url.QueryEscape(appName),
			url.QueryEscape(environmentID),
		),
	}

	var lastErr error
	for attempt := 0; attempt < 6; attempt++ {
		for _, path := range searches {
			var resp searchResponse[applicationSummary]
			if err := c.Get(ctx, path, &resp); err != nil {
				lastErr = err
				continue
			}

			for _, item := range resp.Items {
				if item.EnvironmentID != environmentID {
					continue
				}
				if item.AppName == appName || item.Name == appName {
					match := item
					return &match, nil
				}
			}

			if len(resp.Items) == 1 && resp.Items[0].EnvironmentID == environmentID {
				return &resp.Items[0], nil
			}
		}

		time.Sleep(500 * time.Millisecond)
	}

	if lastErr != nil {
		return nil, lastErr
	}

	return nil, fmt.Errorf("could not find application %q after creation", appName)
}

func (c *Client) SaveGithubProvider(ctx context.Context, req SaveGithubProviderRequest) error {
	return c.Post(ctx, "/application.saveGithubProvider", req, nil)
}

func (c *Client) SaveBuildType(ctx context.Context, req SaveBuildTypeRequest) error {
	return c.Post(ctx, "/application.saveBuildType", req, nil)
}

func (c *Client) SaveEnvironment(ctx context.Context, req SaveEnvironmentRequest) error {
	return c.Post(ctx, "/application.saveEnvironment", req, nil)
}

func (c *Client) StartApplication(ctx context.Context, req StartApplicationRequest) error {
	return c.Post(ctx, "/application.start", req, nil)
}

func (c *Client) DropDeployment(ctx context.Context, applicationID, zipPath, dropBuildPath string) error {
	info, err := os.Stat(zipPath)
	if err != nil {
		return err
	}

	file, err := os.Open(zipPath)
	if err != nil {
		return err
	}
	defer file.Close()

	fields := map[string]string{
		"applicationId": applicationID,
	}
	if strings.TrimSpace(dropBuildPath) != "" {
		fields["dropBuildPath"] = dropBuildPath
	}

	err = c.doMultipartRequest(ctx, "/application.dropDeployment", fields, "zip", filepathBase(zipPath), file)
	if statusErr, ok := err.(*StatusError); ok && statusErr.StatusCode == 413 {
		return fmt.Errorf("drop deployment bundle is too large for Dokploy upload limit (%s)", formatBytes(info.Size()))
	}

	return err
}

func (c *Client) GetApplication(ctx context.Context, applicationID string) (*applicationDetails, error) {
	path := "/application.one?applicationId=" + url.QueryEscape(applicationID)

	var details applicationDetails
	if err := c.Get(ctx, path, &details); err != nil {
		return nil, err
	}

	return &details, nil
}

func FormatEnvMap(env map[string]string) *string {
	if len(env) == 0 {
		return nil
	}

	keys := make([]string, 0, len(env))
	for key := range env {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	lines := make([]string, 0, len(keys))
	for _, key := range keys {
		lines = append(lines, key+"="+env[key])
	}

	value := strings.Join(lines, "\n")
	return &value
}

func filepathBase(path string) string {
	return filepath.Base(path)
}

func formatBytes(size int64) string {
	if size < 1024 {
		return fmt.Sprintf("%dB", size)
	}
	if size < 1024*1024 {
		return fmt.Sprintf("%.1fKB", float64(size)/1024)
	}
	return fmt.Sprintf("%.1fMB", float64(size)/1024/1024)
}
