package fetcher

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

type TwitterFetcher struct {
	BearerToken string
	Query       string
}

type tweetData struct {
	Data []struct {
		Text string `json:"text"`
	} `json:"data"`
}

func (tf *TwitterFetcher) Fetch(ctx context.Context) (Post, error) {
	url := fmt.Sprintf("https://api.twitter.com/2/tweets/search/recent?query=%s&max_results=10", tf.Query)
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return Post{Platform: "twitter"}, err
	}
	req.Header.Set("Authorization", "Bearer "+tf.BearerToken)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return Post{Platform: "twitter"}, err
	}
	defer resp.Body.Close()

	var td tweetData
	if err := json.NewDecoder(resp.Body).Decode(&td); err != nil || len(td.Data) == 0 {
		return Post{Platform: "twitter"}, fmt.Errorf("no tweets or decode error: %v", err)
	}

	for _, t := range td.Data {
		if strings.TrimSpace(t.Text) != "" {
			return Post{Platform: "twitter", Content: t.Text}, nil
		}
	}

	return Post{Platform: "twitter"}, fmt.Errorf("no valid tweet content found")
}
