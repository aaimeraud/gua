package github

import (
	"encoding/json"
	"time"
)

type Event struct {
	Type      EventType       `json:"type"`
	Repo      Repo            `json:"repo"`
	Payload   json.RawMessage `json:"payload"`
	CreatedAt time.Time       `json:"created_at"`
	Actor     Actor           `json:"actor"`
}

type Repo struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type Actor struct {
	Login string `json:"login"`
	Url   string `json:"url"`
}

type EventType string

const (
	PushEvent              EventType = "PushEvent"
	WatchEvent             EventType = "WatchEvent"
	IssuesEvent            EventType = "IssuesEvent"
	IssueCommentEvent      EventType = "IssueCommentEvent"
	DeleteEvent            EventType = "DeleteEvent"
	ForkEvent              EventType = "ForkEvent"
	PullRequestReviewEvent EventType = "PullRequestReviewEvent"
)
