package ollama

import (
	"bytes"
	"encoding/json"
	"net/http"
)

type request struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	Stream bool   `json:"stream"`
}

type response struct {
	Response string `json:"response"`
}

func Generate(prompt string) (string, error) {
	reqBody := request{
		Model:  "qwen2.5-coder:7b",
		Prompt: prompt,
		Stream: false,
	}

	data, _ := json.Marshal(reqBody)

	resp, err := http.Post("http://localhost:11434/api/generate", "application/json", bytes.NewBuffer(data))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var result response
	err = json.NewDecoder(resp.Body).Decode(&result)
	if err != nil {
		return "", err
	}

	return result.Response, nil
}