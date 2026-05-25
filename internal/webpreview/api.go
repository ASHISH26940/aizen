package webpreview

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

var httpClient = &http.Client{Timeout: 30 * time.Second}

func getHeaders() map[string]string {
	headers := map[string]string{
		"Content-Type":         "application/json",
		"X-Webpreview-Version": VERSION,
	}

	auth := GetAuth()
	if auth != nil {
		headers["Authorization"] = "Bearer " + auth.Token
	}
	return headers
}

func doRequest(method, url string, body interface{}) ([]byte, error) {
	var bodyReader io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		bodyReader = bytes.NewReader(jsonBody)
	}

	req, err := http.NewRequest(method, url, bodyReader)
	if err != nil {
		return nil, err
	}

	for k, v := range getHeaders() {
		req.Header.Set(k, v)
	}

	res, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	resBody, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	if res.StatusCode < 200 || res.StatusCode >= 300 {
		var errData struct {
			Error struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		json.Unmarshal(resBody, &errData)
		if errData.Error.Message != "" {
			return nil, fmt.Errorf("%s", errData.Error.Message)
		}
		return nil, fmt.Errorf("Request failed (%d)", res.StatusCode)
	}

	return resBody, nil
}

type UploadPayload struct {
	Files    FileMap `json:"files"`
	Ttl      int     `json:"ttl"`
	Password string  `json:"password,omitempty"`
}

type UploadResponse struct {
	Url     string `json:"url"`
	Expires string `json:"expires"`
	Id      string `json:"id"`
}

func UploadPayloadData(payload UploadPayload) (*UploadResponse, error) {
	data, err := doRequest("POST", API_URL+"/api/upload", payload)
	if err != nil {
		return nil, err
	}

	var res UploadResponse
	if err := json.Unmarshal(data, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

type Deployment struct {
	Id          string `json:"id"`
	Url         string `json:"url"`
	ExpiresAt   string `json:"expiresAt"`
	HasPassword bool   `json:"hasPassword"`
}

type DeploymentsResponse struct {
	Deployments []Deployment `json:"deployments"`
}

func ListDeploys() ([]Deployment, error) {
	data, err := doRequest("GET", API_URL+"/api/deployments", nil)
	if err != nil {
		return nil, err
	}

	var res DeploymentsResponse
	if err := json.Unmarshal(data, &res); err != nil {
		return nil, err
	}
	return res.Deployments, nil
}

func DeleteDeploy(id string) error {
	_, err := doRequest("DELETE", API_URL+"/api/deployments/"+id, nil)
	return err
}

type CheckoutResponse struct {
	Url string `json:"url"`
}

func CreateCheckout() (*CheckoutResponse, error) {
	data, err := doRequest("POST", API_URL+"/api/checkout", nil)
	if err != nil {
		return nil, err
	}

	var res CheckoutResponse
	if err := json.Unmarshal(data, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

type PreflightResponse struct {
	Allowed bool   `json:"allowed"`
	Used    int    `json:"used"`
	Limit   int    `json:"limit"`
	Tier    string `json:"tier"`
}

func CheckPreflight() (*PreflightResponse, error) {
	data, err := doRequest("GET", API_URL+"/api/preflight", nil)
	if err != nil {
		return nil, err
	}

	var res PreflightResponse
	if err := json.Unmarshal(data, &res); err != nil {
		return nil, err
	}
	return &res, nil
}
