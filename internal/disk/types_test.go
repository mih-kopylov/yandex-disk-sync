package disk

import (
	"encoding/json"
	"testing"
	"time"
)

func TestResourceModifiedParsing(t *testing.T) {
	body := `{
		"name": "a.jpg",
		"type": "file",
		"path": "disk:/photos/summer/a.jpg",
		"size": 100,
		"modified": "2026-04-18T13:00:26+00:00",
		"media_type": "image"
	}`

	var r Resource
	if err := json.Unmarshal([]byte(body), &r); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	want := time.Date(2026, 4, 18, 13, 0, 26, 0, time.UTC)
	if !r.Modified.Equal(want) {
		t.Errorf("Modified = %v, want %v", r.Modified, want)
	}
}

func TestResourceModifiedParsingWithFraction(t *testing.T) {
	body := `{"name":"a.jpg","modified":"2026-04-18T13:00:26.123456+00:00"}`

	var r Resource
	if err := json.Unmarshal([]byte(body), &r); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	want := time.Date(2026, 4, 18, 13, 0, 26, 123456000, time.UTC)
	if !r.Modified.Equal(want) {
		t.Errorf("Modified = %v, want %v", r.Modified, want)
	}
}
