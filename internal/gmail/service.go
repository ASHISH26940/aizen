package gmail

import (
	"aizen/internal/ai"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"time"
)

const (
	gmailScope    = "https://www.googleapis.com/auth/gmail.readonly"
	calendarScope = "https://www.googleapis.com/auth/calendar.readonly"
)

type Account struct {
	Name         string `json:"name"`
	Email        string `json:"email"`
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
	RefreshToken string `json:"refresh_token"`
}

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

type Event struct {
	ID          string
	Summary     string
	Description string
	Location    string
	Start       time.Time
	End         time.Time
	AllDay      bool
}

type CalendarSummary struct {
	Account    Account
	TodayCount int
	Events     []Event
}

type AuthSession struct {
	AuthURL     string
	RedirectURL string
	Complete    func(context.Context) (string, error)
}

type Service struct {
	httpClient *http.Client
	aiClient   *ai.Client
	progress   func(string)
}

func NewService(aiClient *ai.Client) *Service {
	return &Service{
		httpClient: &http.Client{Timeout: 15 * time.Second},
		aiClient:   aiClient,
	}
}

func (s *Service) SetProgressReporter(progress func(string)) {
	s.progress = progress
}

func LoadAccounts(path string) ([]Account, error) {
	body, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var accounts []Account
	if err := json.Unmarshal(body, &accounts); err != nil {
		return nil, err
	}

	return accounts, nil
}

func SaveAccounts(path string, accounts []Account) error {
	body, err := json.MarshalIndent(accounts, "", "  ")
	if err != nil {
		return err
	}

	body = append(body, '\n')
	return os.WriteFile(path, body, 0600)
}

func ValidateAccounts(accounts []Account, requireRefreshToken bool) error {
	for i, account := range accounts {
		if strings.TrimSpace(account.Name) == "" {
			return fmt.Errorf("gmail account at index %d is missing name", i)
		}
		if strings.TrimSpace(account.Email) == "" {
			return fmt.Errorf("gmail account %q is missing email", account.Name)
		}
		if strings.TrimSpace(account.ClientID) == "" || strings.TrimSpace(account.ClientSecret) == "" {
			return fmt.Errorf("gmail account %q is missing oauth client credentials", account.Name)
		}
		if requireRefreshToken && strings.TrimSpace(account.RefreshToken) == "" {
			return fmt.Errorf("gmail account %q is missing refresh token; run `aizen gmail auth --account %s` first", account.Name, account.Name)
		}
	}

	return nil
}

func FindAccount(accounts []Account, selected string) (int, Account, error) {
	if len(accounts) == 0 {
		return -1, Account{}, errors.New("no gmail accounts configured")
	}

	if strings.TrimSpace(selected) == "" {
		if len(accounts) == 1 {
			return 0, accounts[0], nil
		}
		return -1, Account{}, errors.New("multiple gmail accounts found; pass --account")
	}

	needle := strings.ToLower(strings.TrimSpace(selected))
	for index, account := range accounts {
		if strings.ToLower(account.Name) == needle || strings.ToLower(account.Email) == needle {
			return index, account, nil
		}
	}

	return -1, Account{}, fmt.Errorf("gmail account %q not found", selected)
}

func FilterAccounts(accounts []Account, selected []string) ([]Account, error) {
	if len(selected) == 0 {
		return accounts, nil
	}

	allowed := make([]string, 0, len(selected))
	for _, name := range selected {
		trimmed := strings.TrimSpace(strings.ToLower(name))
		if trimmed != "" {
			allowed = append(allowed, trimmed)
		}
	}

	filtered := make([]Account, 0, len(allowed))
	for _, account := range accounts {
		if slices.Contains(allowed, strings.ToLower(account.Name)) || slices.Contains(allowed, strings.ToLower(account.Email)) {
			filtered = append(filtered, account)
		}
	}

	if len(filtered) == 0 {
		return nil, fmt.Errorf("no gmail accounts matched %q", strings.Join(selected, ", "))
	}

	return filtered, nil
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

func (s *Service) AnalyzeCalendarToday(ctx context.Context, account Account, tz *time.Location) (CalendarSummary, error) {
	if tz == nil {
		tz = time.Local
	}

	s.reportProgress("Refreshing Google Calendar access token...")
	token, err := s.refreshAccessToken(ctx, account, calendarScope)
	if err != nil {
		return CalendarSummary{}, err
	}

	now := time.Now().In(tz)
	startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, tz)
	endOfDay := startOfDay.Add(24 * time.Hour)

	s.reportProgress("Pulling today's calendar events...")
	events, err := s.listCalendarEvents(ctx, account.Email, token, startOfDay, endOfDay)
	if err != nil {
		return CalendarSummary{}, err
	}

	return CalendarSummary{
		Account:    account,
		TodayCount: len(events),
		Events:     events,
	}, nil
}

func (s *Service) refreshAccessToken(ctx context.Context, account Account, requiredScopes ...string) (string, error) {
	if looksLikePlaceholder(account.RefreshToken) {
		return "", fmt.Errorf("gmail account %q still has the example refresh token; run `aizen gmail auth --account %s` first", account.Name, account.Name)
	}

	values := url.Values{}
	values.Set("client_id", account.ClientID)
	values.Set("client_secret", account.ClientSecret)
	values.Set("refresh_token", account.RefreshToken)
	values.Set("grant_type", "refresh_token")

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://oauth2.googleapis.com/token", strings.NewReader(values.Encode()))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("token refresh failed for %s: %s", account.Name, string(body))
	}

	var tokenResp struct {
		AccessToken string `json:"access_token"`
		Scope       string `json:"scope"`
	}
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return "", err
	}

	if tokenResp.AccessToken == "" {
		return "", errors.New("gmail token refresh returned empty access token")
	}

	if tokenResp.Scope != "" {
		for _, scope := range requiredScopes {
			if !strings.Contains(tokenResp.Scope, scope) {
				return "", fmt.Errorf("google token for %q is missing %s; run `aizen gmail auth --account %s` again", account.Name, scope, account.Name)
			}
		}
	}

	return tokenResp.AccessToken, nil
}

func (s *Service) StartAuthSession(account Account) (*AuthSession, error) {
	if strings.TrimSpace(account.ClientID) == "" || strings.TrimSpace(account.ClientSecret) == "" {
		return nil, fmt.Errorf("gmail account %q is missing client credentials", account.Name)
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}

	redirectURL := fmt.Sprintf("http://%s/callback", listener.Addr().String())
	state, err := randomState()
	if err != nil {
		listener.Close()
		return nil, err
	}

	codeCh := make(chan string, 1)
	errCh := make(chan error, 1)

	mux := http.NewServeMux()
	server := &http.Server{Handler: mux}

	mux.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			select {
			case errCh <- err:
			default:
			}
			http.Error(w, "Failed to parse OAuth callback.", http.StatusBadRequest)
			return
		}

		if r.Form.Get("state") != state {
			select {
			case errCh <- errors.New("oauth state mismatch"):
			default:
			}
			http.Error(w, "OAuth state mismatch.", http.StatusBadRequest)
			return
		}

		if callbackErr := r.Form.Get("error"); callbackErr != "" {
			select {
			case errCh <- fmt.Errorf("google oauth error: %s", callbackErr):
			default:
			}
			http.Error(w, "Google OAuth returned an error.", http.StatusBadRequest)
			return
		}

		code := strings.TrimSpace(r.Form.Get("code"))
		if code == "" {
			select {
			case errCh <- errors.New("oauth callback did not include a code"):
			default:
			}
			http.Error(w, "OAuth callback did not include a code.", http.StatusBadRequest)
			return
		}

		fmt.Fprintln(w, "Gmail authorization succeeded. You can return to the terminal.")
		select {
		case codeCh <- code:
		default:
		}
	})

	go func() {
		_ = server.Serve(listener)
	}()

	values := url.Values{}
	values.Set("client_id", account.ClientID)
	values.Set("redirect_uri", redirectURL)
	values.Set("response_type", "code")
	values.Set("scope", strings.Join([]string{gmailScope, calendarScope}, " "))
	values.Set("access_type", "offline")
	values.Set("prompt", "consent")
	values.Set("include_granted_scopes", "true")
	values.Set("state", state)

	authURL := "https://accounts.google.com/o/oauth2/v2/auth?" + values.Encode()

	return &AuthSession{
		AuthURL:     authURL,
		RedirectURL: redirectURL,
		Complete: func(ctx context.Context) (string, error) {
			defer server.Close()

			select {
			case <-ctx.Done():
				return "", ctx.Err()
			case err := <-errCh:
				return "", err
			case code := <-codeCh:
				return s.exchangeCodeForRefreshToken(ctx, account, code, redirectURL)
			}
		},
	}, nil
}

func (s *Service) exchangeCodeForRefreshToken(ctx context.Context, account Account, code, redirectURL string) (string, error) {
	values := url.Values{}
	values.Set("client_id", account.ClientID)
	values.Set("client_secret", account.ClientSecret)
	values.Set("code", code)
	values.Set("grant_type", "authorization_code")
	values.Set("redirect_uri", redirectURL)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://oauth2.googleapis.com/token", strings.NewReader(values.Encode()))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("authorization code exchange failed for %s: %s", account.Name, string(body))
	}

	var tokenResp struct {
		RefreshToken string `json:"refresh_token"`
		Scope        string `json:"scope"`
	}
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return "", err
	}

	if tokenResp.RefreshToken == "" {
		return "", errors.New("google did not return a refresh token; revoke app access and try again")
	}

	if tokenResp.Scope != "" {
		for _, scope := range []string{gmailScope, calendarScope} {
			if !strings.Contains(tokenResp.Scope, scope) {
				return "", fmt.Errorf("google token for %q is missing %s scope", account.Name, scope)
			}
		}
	}

	return tokenResp.RefreshToken, nil
}

func (s *Service) listCalendarEvents(ctx context.Context, userEmail, accessToken string, start, end time.Time) ([]Event, error) {
	values := url.Values{}
	values.Set("singleEvents", "true")
	values.Set("orderBy", "startTime")
	values.Set("timeMin", start.Format(time.RFC3339))
	values.Set("timeMax", end.Format(time.RFC3339))
	values.Set("maxResults", "100")

	endpoint := fmt.Sprintf("https://www.googleapis.com/calendar/v3/calendars/%s/events?%s", url.PathEscape("primary"), values.Encode())

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("calendar list failed for %s: %s", userEmail, string(body))
	}

	var calendarResp struct {
		Items []struct {
			ID          string `json:"id"`
			Summary     string `json:"summary"`
			Description string `json:"description"`
			Location    string `json:"location"`
			Start       struct {
				Date     string `json:"date"`
				DateTime string `json:"dateTime"`
			} `json:"start"`
			End struct {
				Date     string `json:"date"`
				DateTime string `json:"dateTime"`
			} `json:"end"`
		} `json:"items"`
	}
	if err := json.Unmarshal(body, &calendarResp); err != nil {
		return nil, err
	}

	events := make([]Event, 0, len(calendarResp.Items))
	for _, item := range calendarResp.Items {
		event, err := parseCalendarEvent(item.ID, item.Summary, item.Description, item.Location, item.Start.DateTime, item.Start.Date, item.End.DateTime, item.End.Date)
		if err != nil {
			return nil, err
		}
		events = append(events, event)
	}

	return events, nil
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

	return s.aiClient.AskLocal(prompt.String())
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

func looksLikePlaceholder(value string) bool {
	trimmed := strings.TrimSpace(strings.ToLower(value))
	return trimmed == "" || strings.Contains(trimmed, "google-oauth-refresh-token")
}

func randomState() (string, error) {
	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func parseCalendarEvent(id, summary, description, location, startDateTime, startDate, endDateTime, endDate string) (Event, error) {
	event := Event{
		ID:          id,
		Summary:     strings.TrimSpace(summary),
		Description: strings.TrimSpace(description),
		Location:    strings.TrimSpace(location),
	}

	if startDateTime != "" {
		start, err := time.Parse(time.RFC3339, startDateTime)
		if err != nil {
			return Event{}, err
		}
		event.Start = start

		end, err := time.Parse(time.RFC3339, endDateTime)
		if err != nil {
			return Event{}, err
		}
		event.End = end
		return event, nil
	}

	if startDate != "" {
		start, err := time.Parse("2006-01-02", startDate)
		if err != nil {
			return Event{}, err
		}
		event.Start = start
		event.AllDay = true

		if endDate != "" {
			end, err := time.Parse("2006-01-02", endDate)
			if err != nil {
				return Event{}, err
			}
			event.End = end
		}

		return event, nil
	}

	return Event{}, errors.New("calendar event is missing a start time")
}

func (s *Service) reportProgress(message string) {
	if s.progress != nil && strings.TrimSpace(message) != "" {
		s.progress(message)
	}
}
