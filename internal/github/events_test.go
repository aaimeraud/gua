package github

import (
	"encoding/json"
	"os"
	"testing"
)

func TestDecodeEvents(t *testing.T) {
	// read the test file
	file, err := os.ReadFile("testdata/response.json")
	if err != nil {
		t.Fatalf("read sample: %v", err)
	}

	// decode (unmarshal) and store the Go struct in the `events` variable
	var events []Event
	if err := json.Unmarshal(file, &events); err != nil {
		t.Fatalf("decode sample: %v", err)
	}

	// checks if the file was successfully decoded
	if len(events) == 0 {
		t.Fatal("no events decoded from sample")
	}

	// a zero value means the JSON key was not found,
	// usually because a struct tag in events.go is wrong.
	if events[0].Repo.Name == "" {
		t.Error("Repo.Name is empty")
	}

	if len(events[0].Payload) == 0 {
		t.Error("Payload is empty")
	}

	if events[0].Type == "" {
		t.Error("Type is empty")
	}

	if events[0].CreatedAt.IsZero() {
		t.Error("CreatedAt is at zero")
	}

	if events[0].Actor.Login == "" {
		t.Error("Login is Empty")
	}
}
