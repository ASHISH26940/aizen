package deploy

import (
	"aizen/internal/deploy/dokploy"
	"context"
	"fmt"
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
	fmt.Println("🚀 Starting Dokploy deployment...")

	// 🔴 TEMP STUB (replace with real API flow later)

	// Example future flow:
	// appID := d.createApplication(ctx, input)
	// d.configureProvider(ctx, appID, input)
	// d.setEnv(ctx, appID, input)
	// d.start(ctx, appID)

	return &DeployResult{
		URL:    "http://example.com",
		Status: "mock-deployed",
	}, nil
}