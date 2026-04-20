package planner

import (
	"aizen/internal/ai"
	"aizen/internal/models"
	"encoding/json"
	"fmt"
	"strings"
)

type PlannerService struct {
	AI *ai.Client
}

func NewPlanner(aiClient *ai.Client) *PlannerService {
	return &PlannerService{
		AI: aiClient,
	}
}

func (p *PlannerService) GeneratePlan(tasks []models.Task) ([]PlannedTask, error) {
	if len(tasks) <= 3 {
		return convert(tasks), nil
	}

	if len(tasks) > 10 {
		tasks = tasks[:10]
	}

	prompt := BuildPrompt(tasks)

	resp, err := p.AI.AskLocal(prompt)
	if err != nil || !isvalidPlan(resp) {
		resp, err = p.AI.AskCloud(prompt)
		if err != nil {
			return convert(tasks[:3]), fmt.Errorf("both local and cloud failed")
		}
	}

	resp = sanitizeResponse(resp)

	var result []PlannedTask
	if err := json.Unmarshal([]byte(resp), &result); err != nil {
		return convert(tasks[:3]), fmt.Errorf("planner fallback: invalid AI JSON: %w", err)
	}

	if len(result) == 0 {
		return convert(tasks[:3]), fmt.Errorf("planner fallback: AI returned an empty plan")
	}

	if len(result) > 3 {
		result = result[:3]
	}

	return result, nil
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


func isvalidPlan(resp string)bool{
	resp=sanitizeResponse(resp)
	var result []PlannedTask
	if err:=json.Unmarshal([]byte(resp),&result);err!=nil{
		return false
	}
	return len(result)>=3
}