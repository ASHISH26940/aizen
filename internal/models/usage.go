package models

import "time"

type AIUsage struct {
 ID               uint
 PromptTokens     int
 CompletionTokens int
 CostINR          float64
 CreatedAt        time.Time
}