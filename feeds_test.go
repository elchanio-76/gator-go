package main

import (
	"context"
	"strings"
	"testing"
)

func TestUnescapeFeed(t *testing.T) {
	tests := []struct {
		name        string
		input       *RSSFeed
		wantTitle   string
		wantDesc    string
	}{
		{
			name: "unescapes HTML entities in title and description",
			input: &RSSFeed{Channel: struct {
				Title       string    `xml:"title"`
				Link        string    `xml:"link"`
				Description string    `xml:"description"`
				Item        []RSSItem `xml:"item"`
			}{
				Item: []RSSItem{
					{
						Title:       "Hello &amp; World",
						Description: "&lt;p&gt;Some &quot;content&quot;&lt;/p&gt;",
					},
				},
			}},
			wantTitle: "Hello & World",
			wantDesc:  "<p>Some \"content\"</p>",
		},
		{
			name: "leaves plain text unchanged",
			input: &RSSFeed{Channel: struct {
				Title       string    `xml:"title"`
				Link        string    `xml:"link"`
				Description string    `xml:"description"`
				Item        []RSSItem `xml:"item"`
			}{
				Item: []RSSItem{
					{
						Title:       "Plain title",
						Description: "Plain description",
					},
				},
			}},
			wantTitle: "Plain title",
			wantDesc:  "Plain description",
		},
		{
			name: "handles empty item list",
			input: &RSSFeed{Channel: struct {
				Title       string    `xml:"title"`
				Link        string    `xml:"link"`
				Description string    `xml:"description"`
				Item        []RSSItem `xml:"item"`
			}{
				Item: []RSSItem{},
			}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := unescapeFeed(tt.input)
			if len(got.Channel.Item) == 0 {
				return
			}
			if got.Channel.Item[0].Title != tt.wantTitle {
				t.Errorf("Title: got %q, want %q", got.Channel.Item[0].Title, tt.wantTitle)
			}
			if got.Channel.Item[0].Description != tt.wantDesc {
				t.Errorf("Description: got %q, want %q", got.Channel.Item[0].Description, tt.wantDesc)
			}
		})
	}
}

func TestFetchFeed(t *testing.T) {
	const feedURL = "https://sample-feeds.rowanmanning.com/examples/252e034a6870a2a1e1580f8dd148c795/feed.xml"

	feed, err := fetchFeed(context.Background(), feedURL)
	if err != nil {
		t.Fatalf("fetchFeed returned error: %v", err)
	}

	if feed == nil {
		t.Fatal("fetchFeed returned nil feed")
	}

	if feed.Channel.Title == "" {
		t.Error("expected non-empty channel title")
	}

	if len(feed.Channel.Item) == 0 {
		t.Error("expected at least one item in feed")
	}

	// Verify HTML entities are unescaped in items (unescapeFeed is called internally)
	for i, item := range feed.Channel.Item {
		if strings.Contains(item.Title, "&amp;") || strings.Contains(item.Title, "&lt;") {
			t.Errorf("item[%d] title still contains escaped HTML entities: %q", i, item.Title)
		}
		if strings.Contains(item.Description, "&amp;") || strings.Contains(item.Description, "&lt;") {
			t.Errorf("item[%d] description still contains escaped HTML entities: %q", i, item.Description)
		}
	}
}

func TestFetchFeedCancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // cancel immediately

	_, err := fetchFeed(ctx, "https://sample-feeds.rowanmanning.com/examples/252e034a6870a2a1e1580f8dd148c795/feed.xml")
	if err == nil {
		t.Error("expected error with cancelled context, got nil")
	}
}

func TestFetchFeedInvalidURL(t *testing.T) {
	_, err := fetchFeed(context.Background(), "://not-a-valid-url")
	if err == nil {
		t.Error("expected error for invalid URL, got nil")
	}
}
