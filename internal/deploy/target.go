package deploy

import "context"

type Target interface{
	Deploy(ctx context.Context,input DeployInput)(*DeployResult,error)
}

