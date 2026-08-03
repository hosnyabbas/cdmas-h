package llm

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type OllamaClient struct {
	URL   string
	Model string
}

type ollamaRequest struct {
        Model   string        `json:"model"`
        Prompt  string        `json:"prompt"`
        Stream  bool          `json:"stream"`
        Options ollamaOptions `json:"options"`
}

type ollamaOptions struct {
        Temperature float64 `json:"temperature"`
}

type ollamaResponse struct {
	Response string `json:"response"`
}

func NewOllamaClient(model string) *OllamaClient {
        return &OllamaClient{
                URL:   "http://localhost:11434/api/generate",
                Model: model,
        }
}

func (c *OllamaClient) Generate(prompt string) (string, error) {

	reqBody := ollamaRequest{
        Model:  c.Model,
        Prompt: prompt,
        Stream: false,
        Options: ollamaOptions{
                Temperature: 0,
        },
}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	resp, err := http.Post(
		c.URL,
		"application/json",
		bytes.NewBuffer(jsonBody),
	)

	if err != nil {
		return "", err
	}

	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var result ollamaResponse

	err = json.Unmarshal(body, &result)
	if err != nil {
		return "", err
	}

	fmt.Println("========== RAW LLM RESPONSE ==========")
	fmt.Println(result.Response)
	fmt.Println("======================================")

	if result.Response == "" {
		return "", fmt.Errorf("empty response")
	}

	return result.Response, nil
}

func (c *OllamaClient) GetModel() string {
	return c.Model
}

func (c *OllamaClient) ModelName() string {
	return c.Model
}
