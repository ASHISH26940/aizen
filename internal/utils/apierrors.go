package utils

type APIError struct {
	Code    string
	Message string
	Issues  []Issue
	Source  string // dokploy | cloudflare
}
 
type Issue struct {
	Path    []string
	Message string
}
 
func (e *APIError) Error() string {
	if e == nil {
		return ""
	}
 
	base := e.Code + ": " + e.Message
 
	if len(e.Issues) > 0 {
		return base + " → " + e.Issues[0].Message
	}
 
	return base
}