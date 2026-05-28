package gmail

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Message struct {
	ID       string
	ThreadID string
	From     string
	Subject  string
	Snippet  string
	Date     time.Time
}

type Summary struct {
	Account      Account
	TodayCount   int
	SampledMails []Message
	Analysis     string
}

func (s *Service) AnalyzeToday(ctx context.Context, account Account, summarizeCount int, tz *time.Location) (Summary, error) {
	if tz == nil {
		tz = time.Local
	}

	s.reportProgress("Refreshing Gmail access token...")
	token, err := s.refreshAccessToken(ctx, account, gmailScope)
	if err != nil {
		return Summary{}, err
	}

	now := time.Now().In(tz)
	startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, tz)
	query := fmt.Sprintf("after:%d", startOfDay.Unix())
	s.reportProgress("Pulling today's message list...")
	messageIDs, err := s.listMessageIDs(ctx, account.Email, token, query)
	if err != nil {
		return Summary{}, err
	}

	summary := Summary{
		Account:    account,
		TodayCount: len(messageIDs),
	}

	if summarizeCount <= 0 || len(messageIDs) == 0 {
		return summary, nil
	}

	limit := summarizeCount
	if limit > len(messageIDs) {
		limit = len(messageIDs)
	}

	s.reportProgress(fmt.Sprintf("Fetching %d message sample(s)...", limit))
	messages := make([]Message, 0, limit)
	for _, messageID := range messageIDs[:limit] {
		msg, err := s.getMessage(ctx, account.Email, token, messageID)
		if err != nil {
			return Summary{}, err
		}
		messages = append(messages, msg)
	}

	summary.SampledMails = messages

	if s.aiClient != nil {
		s.reportProgress("Generating AI summary...")
		analysis, err := s.summarizeMessages(account, messages)
		if err != nil {
			return Summary{}, err
		}
		summary.Analysis = analysis
	}

	return summary, nil
}

func (s *Service) listMessageIDs(ctx context.Context, userEmail, accessToken, query string) ([]string, error) {
	nextPageToken := ""
	ids := make([]string, 0)

	for {
		endpoint := fmt.Sprintf("https://gmail.googleapis.com/gmail/v1/users/%s/messages?maxResults=100&q=%s", url.PathEscape(userEmail), url.QueryEscape(query))
		if nextPageToken != "" {
			endpoint += "&pageToken=" + url.QueryEscape(nextPageToken)
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			return nil, err
		}

		req.Header.Set("Authorization", "Bearer "+accessToken)

		resp, err := s.httpClient.Do(req)
		if err != nil {
			return nil, err
		}

		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			return nil, err
		}

		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("gmail list failed for %s: %s", userEmail, string(body))
		}

		var listResp struct {
			Messages []struct {
				ID string `json:"id"`
			} `json:"messages"`
			NextPageToken string `json:"nextPageToken"`
		}
		if err := json.Unmarshal(body, &listResp); err != nil {
			return nil, err
		}

		for _, item := range listResp.Messages {
			ids = append(ids, item.ID)
		}

		if listResp.NextPageToken == "" {
			break
		}

		nextPageToken = listResp.NextPageToken
	}

	return ids, nil
}

func (s *Service) getMessage(ctx context.Context, userEmail, accessToken, messageID string) (Message, error) {
	endpoint := fmt.Sprintf("https://gmail.googleapis.com/gmail/v1/users/%s/messages/%s?format=metadata&metadataHeaders=From&metadataHeaders=Subject&metadataHeaders=Date", url.PathEscape(userEmail), url.PathEscape(messageID))

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return Message{}, err
	}

	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return Message{}, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return Message{}, err
	}

	if resp.StatusCode != http.StatusOK {
		return Message{}, fmt.Errorf("gmail get message failed for %s: %s", userEmail, string(body))
	}

	var messageResp struct {
		ID           string `json:"id"`
		ThreadID     string `json:"threadId"`
		Snippet      string `json:"snippet"`
		InternalDate string `json:"internalDate"`
		Payload      struct {
			Headers []struct {
				Name  string `json:"name"`
				Value string `json:"value"`
			} `json:"headers"`
			Body struct {
				Data string `json:"data"`
			} `json:"body"`
		} `json:"payload"`
	}
	if err := json.Unmarshal(body, &messageResp); err != nil {
		return Message{}, err
	}

	message := Message{
		ID:       messageResp.ID,
		ThreadID: messageResp.ThreadID,
		Snippet:  cleanSnippet(messageResp.Snippet),
	}

	for _, header := range messageResp.Payload.Headers {
		switch strings.ToLower(header.Name) {
		case "from":
			message.From = header.Value
		case "subject":
			message.Subject = header.Value
		case "date":
			if parsed, err := mailTime(header.Value); err == nil {
				message.Date = parsed
			}
		}
	}

	if message.Snippet == "" && messageResp.Payload.Body.Data != "" {
		decoded, err := base64.RawURLEncoding.DecodeString(messageResp.Payload.Body.Data)
		if err == nil {
			message.Snippet = cleanSnippet(string(decoded))
		}
	}

	return message, nil
}

func (s *Service) summarizeMessages(account Account, messages []Message) (string, error) {
	var prompt bytes.Buffer
	prompt.WriteString("Summarize today's emails for this Gmail account.\n")
	prompt.WriteString("Keep it concise. Group similar emails, highlight anything urgent, and mention likely action items.\n")
	prompt.WriteString("Start with exactly one short line in this format: Verdict: Mostly job-related, Verdict: Mixed inbox, or Verdict: Mostly ads/promotions.\n")
	prompt.WriteString("Use Mostly job-related when the sampled emails are mainly hiring, applications, interviews, recruiter outreach, work updates, or professional communication.\n")
	prompt.WriteString("Use Mostly ads/promotions when the sampled emails are mainly newsletters, discounts, product promos, creator promos, marketing, or social notifications.\n")
	prompt.WriteString("Use Mixed inbox when neither side clearly dominates.\n")
	prompt.WriteString("Account: ")
	prompt.WriteString(account.Email)
	prompt.WriteString("\n\n")

	for i, message := range messages {
		fmt.Fprintf(&prompt, "Email %d\n", i+1)
		fmt.Fprintf(&prompt, "From: %s\n", message.From)
		fmt.Fprintf(&prompt, "Subject: %s\n", message.Subject)
		fmt.Fprintf(&prompt, "Snippet: %s\n\n", message.Snippet)
	}

	return s.aiClient.Ask(prompt.String())
}

func cleanSnippet(input string) string {
	snippet := strings.TrimSpace(input)
	snippet = strings.ReplaceAll(snippet, "\n", " ")
	snippet = strings.ReplaceAll(snippet, "\r", " ")
	return strings.Join(strings.Fields(snippet), " ")
}

func mailTime(value string) (time.Time, error) {
	layouts := []string{
		time.RFC1123Z,
		time.RFC1123,
		time.RFC822Z,
		time.RFC822,
		time.RFC850,
		time.ANSIC,
	}

	for _, layout := range layouts {
		parsed, err := time.Parse(layout, value)
		if err == nil {
			return parsed, nil
		}
	}

	return time.Time{}, fmt.Errorf("could not parse mail date %q", value)
}
