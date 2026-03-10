package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/ThanadolU/simple-multi-language-linter/cache"
	"github.com/ThanadolU/simple-multi-language-linter/models"
	"github.com/ThanadolU/simple-multi-language-linter/utils"
)

func AnalyzeCode(language, code string) ([]models.Issue, error) {

	key := language + ":" + code

	if cached, found := cache.LintCache.Get(key); found {
		return cached, nil
	}

	prompt := `
	You are a code linter.

	Analyze the following ` + language + ` code and identify logic errors.

	Return ONLY valid JSON.

	Return exactly this format:

	{
		"issues":[
			{
				"line": number,
				"error": "short title",
				"explanation": "why this is wrong",
				"fix": "correct code"
			}
		]
	}

	If there are no issues, return:

	{"issues":[]}

	Code:
	` + code

	model := os.Getenv("GROQ_MODEL")

	body := map[string]interface{}{
		"model": model,
		"messages": []map[string]string{
			{
				"role": "user",
				"content": prompt,
			},
		},
	}

	jsonData, _ := json.Marshal(body)

	apiURL := os.Getenv("GROQ_API_URL")

	req, err := http.NewRequest(
		"POST",
		apiURL,
		bytes.NewBuffer(jsonData),
	)
	if err != nil {
		return nil, err
	}

	apiKey := os.Getenv("GROQ_API_KEY")

	req.Header.Set("Authorization", "Bearer " + apiKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 30 * time.Second}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("groq API returned status %d", resp.StatusCode)
	}

	var groqResp models.GroqResponse

	if err := json.NewDecoder(resp.Body).Decode(&groqResp); err != nil {
		return nil, fmt.Errorf("failed to decode groq response: %w", err)
	}

	if len(groqResp.Choices) == 0 {
		return nil, fmt.Errorf("groq returned empty choices")
	}

	content := groqResp.Choices[0].Message.Content

	cleanedJSON := utils.CleanJSON(content)

	var lintResp models.LintResponse

	err = json.Unmarshal([]byte(cleanedJSON), &lintResp)
	if err != nil {
		return nil, err
	}

	cache.LintCache.Set(key, lintResp.Issues, 10*time.Second)

	return lintResp.Issues, nil
}