package webpreview

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os/exec"
	"runtime"
	"time"

	"github.com/google/uuid"
)

func OpenBrowser(url string) bool {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "linux":
		cmd = exec.Command("xdg-open", url)
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", "", url)
	default:
		return false
	}
	err := cmd.Start()
	return err == nil
}

func PerformLogin() (string, error) {
	state := uuid.New().String()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}

	port := listener.Addr().(*net.TCPAddr).Port

	tokenChan := make(chan string)
	errChan := make(chan error)

	mux := http.NewServeMux()
	server := &http.Server{Handler: mux}
	mux.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {
		token := r.URL.Query().Get("token")
		if token != "" {
			username := r.URL.Query().Get("username")
			if username == "" {
				username = "Unknown"
			}

			req, _ := http.NewRequest("GET", API_URL+"/api/me", nil)
			req.Header.Set("Authorization", "Bearer "+token)
			req.Header.Set("X-Webpreview-Version", VERSION)
			if res, err := httpClient.Do(req); err == nil && res.StatusCode == 200 {
				var data struct {
					Username string `json:"username"`
				}
				json.NewDecoder(res.Body).Decode(&data)
				res.Body.Close()
				if data.Username != "" {
					username = data.Username
				}
			}

			SaveAuth(AuthConfig{Token: token, Username: username})

			fmt.Fprintf(w, "Logged in! You can close this window.")
			tokenChan <- username
		} else {
			http.Error(w, "Login failed. Go back to the terminal.", 400)
			errChan <- fmt.Errorf("No token received")
		}
	})

	go func() {
		server.Serve(listener)
	}()

	authUrl := fmt.Sprintf("%s/auth/github?state=%s&port=%d", API_URL, state, port)

	fmt.Println("  Opening browser...")
	if !OpenBrowser(authUrl) {
		fmt.Printf("  Open this URL in your browser:\n\n  %s\n\n", authUrl)
	}

	select {
	case username := <-tokenChan:
		server.Close()
		return username, nil
	case err := <-errChan:
		server.Close()
		return "", err
	case <-time.After(2 * time.Minute):
		server.Close()
		return "", fmt.Errorf("Timeout")
	}
}

type Subscription struct {
	Tier string `json:"tier"`
}

func GetSubscription() (*Subscription, error) {
	data, err := doRequest("GET", API_URL+"/api/subscription", nil)
	if err != nil {
		return nil, err
	}

	var res Subscription
	if err := json.Unmarshal(data, &res); err != nil {
		return nil, err
	}
	return &res, nil
}
