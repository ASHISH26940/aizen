package planner

import (
	"aizen/internal/ai"
	"aizen/internal/models"
	"encoding/json"
	"strings"
)

type PlannerService struct {
	AI ai.AIClient
}

func NewPlanner(aiClient ai.AIClient) *PlannerService {
	return &PlannerService{
		AI: aiClient,
	}
}

func (p *PlannerService) GeneratePlan(tasks []models.Task) []PlannedTask {
	if len(tasks) <= 3 {
		return convert(tasks)
	}

	if len(tasks) > 10 {
		tasks = tasks[:10]
	}

	prompt := BuildPrompt(tasks)

	resp, err := p.AI.Ask(prompt)
	if err != nil {
		return convert(tasks[:3])
	}

	resp = sanitizeResponse(resp)

	var result []PlannedTask
	if err := json.Unmarshal([]byte(resp), &result); err != nil || len(result) == 0 {
		return convert(tasks[:3])
	}

	if len(result) > 3 {
		result = result[:3]
	}

	return result
}

func sanitizeResponse(resp string) string {
	resp = strings.TrimSpace(resp)
	resp = strings.TrimPrefix(resp, "```json")
	resp = strings.TrimPrefix(resp, "```")
	resp = strings.TrimSuffix(resp, "```")
	resp = strings.TrimSpace(resp)

	start := strings.Index(resp, "[")
	end := strings.LastIndex(resp, "]")
	if start >= 0 && end >= start {
		resp = resp[start : end+1]
	}

	return strings.TrimSpace(resp)
}

func convert(tasks []models.Task) []PlannedTask {
	var res []PlannedTask
	for _, t := range tasks {
		res = append(res, PlannedTask{
			Title:  t.Title,
			Reason: "Auto Selected",
		})
	}
	return res
}
