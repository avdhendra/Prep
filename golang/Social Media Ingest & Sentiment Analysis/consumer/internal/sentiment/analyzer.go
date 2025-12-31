package sentiment

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
)

type HTTPAnalyzer struct {
	apiURL string
}

func NewHTTPAnalyzer() *HTTPAnalyzer {
	url := os.Getenv("SENTIMENT_API_URL")
	if url == "" {
		url = "http://localhost:8000"
	}
	return &HTTPAnalyzer{apiURL: url}
}

func (a *HTTPAnalyzer) Analyze(text string) (string, error) {
	payload := map[string]string{"text": text}
	b, _ := json.Marshal(payload)
	resp, err := http.Post(a.apiURL+"/analyze", "application/json", bytes.NewBuffer(b))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	var sr struct {
		Sentiment string `json:"sentiment"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&sr); err != nil {
		return "", err
	}
	return sr.Sentiment, nil
}