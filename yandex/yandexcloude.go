package yandex

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

type Prompt struct {
	ID        string            `json:"id"`
	Variables map[string]string `json:"variables,omitempty"`
}

type request struct {
	Prompt Prompt `json:"prompt"`
	Input  string `json:"input"`
}

type response struct {
	Output []struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
	} `json:"output"`
}

func Classify(text string) (string, error) {
	apiKey := os.Getenv("YANDEX_API_KEY")
	folderID := os.Getenv("YANDEX_FOLDER_ID")
	promptID := os.Getenv("YANDEX_PROMPT_ID")

	if apiKey == "" || folderID == "" || promptID == "" {
		return "", fmt.Errorf("missing required env vars: YANDEX_API_KEY, YANDEX_FOLDER_ID, YANDEX_PROMPT_ID")
	}

	reqData := request{
		Prompt: Prompt{ID: promptID},
		Input:  text,
	}

	jsonData, err := json.Marshal(reqData)
	if err != nil {
		return "", fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequest("POST", "https://ai.api.cloud.yandex.net/v1/responses", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Api-Key "+apiKey)
	req.Header.Set("OpenAI-Project", folderID)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("http request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("status %s: %s", resp.Status, string(body))
	}

	var respData response
	if err := json.Unmarshal(body, &respData); err != nil {
		return "", fmt.Errorf("ошибка парсинга JSON: %w, тело: %s", err, string(body))
	}

	if len(respData.Output) == 0 || len(respData.Output[0].Content) == 0 {
		return "", fmt.Errorf("неожиданный формат ответа: поле output или content пусто, тело: %s", string(body))
	}

	category := respData.Output[0].Content[0].Text
	if category == "" {
		return "", fmt.Errorf("API вернул пустую категорию, тело: %s", string(body))
	}
	return category, nil
}
