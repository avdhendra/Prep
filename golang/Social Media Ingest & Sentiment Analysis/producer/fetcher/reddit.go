// fetcher/reddit.go
package fetcher

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

type RedditFetcher struct {
	Subreddit string
}

type redditResponse struct {
	Data struct {
		Children []struct {
			Data struct {
				Title string `json:"title"`
			} `json:"data"`
		} `json:"children"`
	} `json:"data"`
}

func (rf *RedditFetcher) Fetch(ctx context.Context) (Post, error) {
	url := fmt.Sprintf("https://www.reddit.com/r/%s/hot.json?limit=10", rf.Subreddit)
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return Post{Platform: "reddit"}, err
	}
	req.Header.Set("User-Agent", "go-kafka-producer")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return Post{Platform: "reddit"}, err
	}
	defer resp.Body.Close()

	var rr redditResponse
	if err := json.NewDecoder(resp.Body).Decode(&rr); err != nil {
		return Post{Platform: "reddit"}, err
	}

	for _, child := range rr.Data.Children {
		if title := strings.TrimSpace(child.Data.Title); title != "" {
			return Post{Platform: "reddit", Content: title}, nil
		}
	}

	return Post{Platform: "reddit"}, fmt.Errorf("no valid reddit post found")
}
