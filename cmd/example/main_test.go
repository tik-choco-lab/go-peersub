package main

import (
	"errors"
	"testing"
)

func TestResultText(t *testing.T) {
	connectionErr := errors.New("connection refused")
	tests := []struct {
		name   string
		format func(string, error) string
		err    error
		want   string
	}{
		{"publish success", publishResultText, nil, "Published to chat"},
		{"publish error", publishResultText, connectionErr, "Error: could not publish to chat: connection refused. Check your connection and retry the pub command."},
		{"subscribe success", subscribeResultText, nil, "Subscribed to chat"},
		{"subscribe error", subscribeResultText, connectionErr, "Error: could not subscribe to chat: connection refused. Check your connection and retry with 'sub chat'."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.format("chat", tt.err); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
