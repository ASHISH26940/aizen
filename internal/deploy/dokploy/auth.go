package dokploy

import (
	"aizen/internal/utils"
	"context"
	"fmt"
	"strings"
)

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginResponse struct {
	Token string `json:"token"`
	User  struct {
		ID    string `json:"id"`
		Email string `json:"email"`
		Name  string `json:"name"`
	} `json:"user"`
}

func (c *Client) Login(ctx context.Context, email, password string) error {
	email = strings.TrimSpace(email)
	if email == "" {
		return fmt.Errorf("email cannot be empty")
	}
	if password == "" {
		return fmt.Errorf("password cannot be empty")
	}

	payload := loginRequest{
		Email:    email,
		Password: password,
	}
	var resp loginResponse

	err := c.doRequest(ctx, "POST", "/auth/sign-in/email", payload, &resp)
	if err != nil {
		return err
	}

	return nil
}

func (c *Client) CheckAuth(ctx context.Context) (bool, error) {
	err := c.doRequest(ctx, "GET", "/application.one?applicationId=invalid", nil, nil)
	if err == nil {
		return true, nil
	}

	if apiErr, ok := err.(*utils.APIError); ok {
		if apiErr.Code == "UNAUTHORIZED" {
			return false, nil
		}

		if apiErr.Code == "NOT_FOUND" {
			return true, nil
		}

		return false, fmt.Errorf("dokploy auth check failed: %w", err)
	}

	if statusErr, ok := err.(*StatusError); ok {
		if statusErr.StatusCode == 401 {
			return false, nil
		}

		return false, fmt.Errorf("dokploy auth check failed: %w", err)
	}

	return false, fmt.Errorf("dokploy auth check failed: %w", err)
}
