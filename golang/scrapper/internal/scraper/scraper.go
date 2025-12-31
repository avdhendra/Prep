package scraper

// Scraper defines the interface for all scrapers.
type Scraper interface {
	Scrape(job interface{}) (interface{}, error)
}

// YouTubeScraper implements the Scraper interface for YouTube.
type YouTubeScraper struct{}

func NewYouTubeScraper() *YouTubeScraper {
	return &YouTubeScraper{}
}

func (s *YouTubeScraper) Scrape(job interface{}) (interface{}, error) {
	// TODO: Implement YouTube scraping logic
	return nil, nil
}
