package gmail

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
)

type Account struct {
	Name         string `json:"name"`
	Email        string `json:"email"`
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
	RefreshToken string `json:"refresh_token"`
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

func looksLikePlaceholder(value string) bool {
	trimmed := strings.TrimSpace(strings.ToLower(value))
	return trimmed == "" || strings.Contains(trimmed, "google-oauth-refresh-token")
}
