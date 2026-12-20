package github

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

// Client fetches public data from the GitHub REST API.
// create one with NewClient; the zero value is not usable.
type Client struct {
	baseURL    string
	httpClient *http.Client
}

// NewClient returns a Client configured for api.github.com.
// (Go has no constructors: NewXxx is a naming convention.)
func NewClient() *Client {
	return &Client{
		baseURL:    "https://api.github.com",
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}
}

func (c *Client) FetchEvents(username string) ([]Event, error) {
	eventsEndpointURL := fmt.Sprintf("%s/users/%s/events", c.baseURL, url.PathEscape(username))

	// creates the request
	req, err := http.NewRequest(http.MethodGet, eventsEndpointURL, nil)
	if err != nil {
		return nil, fmt.Errorf("http GET request: %w", err)
	}

	// adds required (User-Agent) and recommended headers
	req.Header.Set("User-Agent", "GUA (Github User Activity)")
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2026-03-10")

	// sends the request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch events for %s: %w", username, err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch events for %s: unexpected status %d", username, resp.StatusCode)
	}

	// decodes the response
	decoder := json.NewDecoder(resp.Body)

	var events []Event
	// adds the api data in the `events` variable (and handle the error)
	if err := decoder.Decode(&events); err != nil {
		return nil, fmt.Errorf("decode events for %s: %w", username, err)
	}

	return events, nil
}
