package planner

import (
	"aizen/internal/models"
	"fmt"
	"strings"
)

func BuildPrompt(tasks []models.Task) string {
	var sb strings.Builder

	sb.WriteString(`You are a strict productivity planner.

Select the 3 most important tasks.

Use the provided fields to judge:
- urgency: due date pressure
- impact: importance and priority
- effort: estimate_minutes

Return ONLY valid JSON.
Do not include markdown, explanations, numbering, or any text before or after the JSON.
Return exactly an array in this format:
[
  { "title": "...", "reason": "..." },
  { "title": "...", "reason": "..." },
  { "title": "...", "reason": "..." }
]

Tasks:
`)

	for _, t := range tasks {
		sb.WriteString(formatTaskForPrompt(t))
	}

	return sb.String()
}

func formatTaskForPrompt(task models.Task) string {
	parts := []string{
		fmt.Sprintf("title=%q", task.Title),
		fmt.Sprintf("priority=%d", task.Priority),
		fmt.Sprintf("importance=%d", task.Importance),
		fmt.Sprintf("estimate_minutes=%d", task.EstimateMinutes),
	}

	if task.Category != "" {
		parts = append(parts, fmt.Sprintf("category=%q", task.Category))
	}

	if task.DueDate != nil {
		parts = append(parts, fmt.Sprintf("due_date=%s", task.DueDate.Format("2006-01-02")))
	} else {
		parts = append(parts, "due_date=null")
	}

	return "- " + strings.Join(parts, ", ") + "\n"
}
