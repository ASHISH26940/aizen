package gmail

import (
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
	"strings"
)

type AuthSession struct {
	AuthURL     string
	RedirectURL string
	Complete    func(context.Context) (string, error)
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

func randomState() (string, error) {
	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(buf), nil
}
