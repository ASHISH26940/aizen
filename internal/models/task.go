package models

import "time"

type Task struct {
	ID              uint
	Title           string
	Status          string
	Priority        int
	Importance      int
	EstimateMinutes int
	Category        string
	DueDate         *time.Time
	CreatedAt       time.Time
	CompletedAt     *time.Time
}
