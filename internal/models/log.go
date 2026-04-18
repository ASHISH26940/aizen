package models

import "time"

type Log struct{
	ID uint
	Action string
	Meta string
	CreatedAt time.Time
}