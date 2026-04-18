package utils

import "time"


func Today()string{
	return time.Now().Format("02-01-2006")
}

func Now()string{
	return time.Now().Format("02-01-2006 15:04:05")
}