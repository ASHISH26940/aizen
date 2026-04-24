package dokploy

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	appErr "aizen/internal/utils"
)

type Client struct {
	BaseURL    string
	HTTPClient *http.Client
	cookieFile string
}

type StatusError struct {
	StatusCode int
}

func (e *StatusError) Error() string {
	if e == nil {
		return ""
	}

	return fmt.Sprintf("request failed: %d", e.StatusCode)
}

func NewClient(baseURL string) (*Client, error) {
	baseURL = strings.TrimSpace(baseURL)
	if baseURL == "" {
		return nil, fmt.Errorf("DOCKPLOY_URL is not set")
	}

	baseURL = strings.TrimRight(baseURL, "/")

	if _, err := url.ParseRequestURI(baseURL); err != nil {
		return nil, fmt.Errorf("invalid DOCKPLOY_URL: %w", err)
	}

	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create cookie jar: %w", err)
	}

	c := &Client{
		BaseURL: baseURL,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
			Jar:     jar,
		},
		cookieFile: defaultCookiePath(),
	}

	_ = c.loadCookies()

	return c, nil
}

func defaultCookiePath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ".aizen_dokploy_cookies.json"
	}
	return filepath.Join(home, ".aizen", "dokploy", "cookies.json")
}

func (c *Client) saveCookies() error {
	u, err := url.Parse(c.BaseURL)
	if err != nil {
		return err
	}

	cookies := c.HTTPClient.Jar.Cookies(u)

	data, err := json.Marshal(cookies)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(c.cookieFile), os.ModePerm); err != nil {
		return err
	}

	return os.WriteFile(c.cookieFile, data, 0600)
}

func (c *Client) loadCookies() error {
	data, err := os.ReadFile(c.cookieFile)
	if err != nil {
		return nil // not fatal
	}

	var cookies []*http.Cookie
	if err := json.Unmarshal(data, &cookies); err != nil {
		return err
	}

	u, err := url.Parse(c.BaseURL)
	if err != nil {
		return err
	}

	c.HTTPClient.Jar.SetCookies(u, cookies)
	return nil
}

func (c *Client) doRequest(ctx context.Context, method, path string, body any, out any) error {
	fullURL := c.BaseURL + path

	var reqBody *bytes.Buffer
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("marshal error: %w", err)
		}
		reqBody = bytes.NewBuffer(b)
	} else {
		reqBody = &bytes.Buffer{}
	}

	req, err := http.NewRequestWithContext(ctx, method, fullURL, reqBody)
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	_ = c.saveCookies()

	if resp.StatusCode >= 400 {
		var apiErr appErr.APIError
		_ = json.NewDecoder(resp.Body).Decode(&apiErr)

		if apiErr.Code != "" {
			apiErr.Source = "dokploy"
			return &apiErr
		}

		return &StatusError{StatusCode: resp.StatusCode}
	}

	if out != nil {
		if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
			return fmt.Errorf("decode error: %w", err)
		}
	}

	return nil
}

func (c *Client) Post(ctx context.Context, path string, body any, out any) error {
	return c.doRequest(ctx, http.MethodPost, path, body, out)
}

func (c *Client) Get(ctx context.Context, path string, out any) error {
	return c.doRequest(ctx, http.MethodGet, path, nil, out)
}

func (c *Client) doMultipartRequest(ctx context.Context, path string, fields map[string]string, fileField, fileName string, file io.Reader) error {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	for key, value := range fields {
		if err := writer.WriteField(key, value); err != nil {
			return err
		}
	}

	part, err := writer.CreateFormFile(fileField, fileName)
	if err != nil {
		return err
	}

	if _, err := io.Copy(part, file); err != nil {
		return err
	}

	if err := writer.Close(); err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+path, &body)
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	_ = c.saveCookies()

	if resp.StatusCode >= 400 {
		var apiErr appErr.APIError
		_ = json.NewDecoder(resp.Body).Decode(&apiErr)
		if apiErr.Code != "" {
			apiErr.Source = "dokploy"
			return &apiErr
		}

		return &StatusError{StatusCode: resp.StatusCode}
	}

	return nil
}
