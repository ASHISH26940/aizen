package gmail

import (
	"aizen/internal/ai"
	"net/http"
	"strings"
	"time"
)

const (
	gmailScope    = "https://www.googleapis.com/auth/gmail.readonly"
	calendarScope = "https://www.googleapis.com/auth/calendar.readonly"
)

type Service struct {
	httpClient *http.Client
	aiClient   ai.AIClient
	progress   func(string)
}

func NewService(aiClient ai.AIClient) *Service {
	return &Service{
		httpClient: &http.Client{Timeout: 15 * time.Second},
		aiClient:   aiClient,
	}
}

func (s *Service) SetProgressReporter(progress func(string)) {
	s.progress = progress
}

func (s *Service) reportProgress(message string) {
	if s.progress != nil && strings.TrimSpace(message) != "" {
		s.progress(message)
	}
}
