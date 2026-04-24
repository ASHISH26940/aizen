package deploy

import "time"


type DeployInput struct{
	Name string
	SourceType string // github | docker | compose | local
	Repo string
	Branch string
	Env map[string]string
	Framework string
}


type DeployResult struct{
	URL string
	Status string
	Target string
	Duration time.Duration
}


type Stage string



const (
	StageDetect Stage="detect"
	StageBuid Stage="build"
	StageDeploy Stage="deploy"
	StageComplete Stage="complete"
)

