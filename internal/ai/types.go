package ai

type AIClient interface {
	Ask(prompt string) (string, error)
}
