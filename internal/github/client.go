package github

import (
	"encoding/json"
	"net/http"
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
}
