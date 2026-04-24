package deploy

import "time"

type DeployInput struct {
	Name          string
	AppName       string
	Description   string
	SourceType    string // github | docker | compose | local
	EnvironmentID string
	GitProviderID string
	RepoOwner     string
	RepoName      string
	Branch        string
	BuildPath     string
	BuildType     string
	TriggerType   string
	Env           map[string]string
	ProjectDir    string
	EntrypointDir string
}

type DeployResult struct {
	ApplicationID string
	URL           string
	Status        string
	Message       string
	Target        string
	Duration      time.Duration
}

type Stage string

const (
	StageDetect   Stage = "detect"
	StageBuild    Stage = "build"
	StageDeploy   Stage = "deploy"
	StageComplete Stage = "complete"
)
