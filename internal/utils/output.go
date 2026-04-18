package utils

import "fmt"

func Success(msg string) {
	fmt.Println("✔", msg)
}

func Error(msg string) {
	fmt.Println("✘", msg)
}

func Info(msg string) {
	fmt.Println("➜", msg)
}