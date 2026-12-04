package main

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestParseLineCommands(t *testing.T) {
	tests := []struct {
		line string
		want []string
	}{
		{"SUB news", []string{"sub", "news"}},
		{"Help", []string{"help"}},
		{"quit", []string{"exit"}},
		{"QUIT", []string{"exit"}},
		{"pub News Hello", []string{"pub", "News", "Hello"}},
	}
	for _, tt := range tests {
		t.Run(tt.line, func(t *testing.T) {
			if got := parseLine(tt.line); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("parseLine(%q) = %q, want %q", tt.line, got, tt.want)
			}
		})
	}
}

func TestSubscriptions(t *testing.T) {
	topics := subscriptions{}
	if got := topics.listText(); !strings.Contains(got, "sub <topic>") {
		t.Errorf("empty list %q omits the subscribe command", got)
	}

	connectionErr := errors.New("connection refused")
	if got := topics.subscribe("news", func() error { return connectionErr }); got != subscribeResultText("news", connectionErr) {
		t.Errorf("failed subscription = %q", got)
	}
	if len(topics) != 0 {
		t.Fatal("failed subscription added a topic")
	}

	if got := topics.subscribe("news", func() error { return nil }); got != "Subscribed to news" {
		t.Errorf("first subscription = %q", got)
	}
	if got := topics.subscribe("news", func() error {
		t.Fatal("duplicate subscription registered a handler")
		return nil
	}); got != "Already subscribed to news" {
		t.Errorf("duplicate subscription = %q", got)
	}

	topics.subscribe("chat", func() error { return nil })
	if got := topics.listText(); got != "Subscribed topics: chat, news" {
		t.Errorf("active list = %q", got)
	}
}

func TestHelpText(t *testing.T) {
	const fullList = "Commands: sub <topic>, pub <topic> <message>, topics, help, exit, quit"
	for _, tt := range []struct {
		line, want string
	}{
		{"help", fullList},
		{"help pub", "Usage: pub <topic> <message>\nExample: pub news hello"},
		{"help sub", "Usage: sub <topic>\nExample: sub news"},
		{"help pbu", `Unknown command "pbu". Did you mean help pub? ` + fullList},
		{"help xyz", `Unknown command "xyz". ` + fullList},
	} {
		t.Run(tt.line, func(t *testing.T) {
			if got := helpText(parseLine(tt.line)[1:]); got != tt.want {
				t.Errorf("help output = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestUnknownCommandText(t *testing.T) {
	for _, tt := range []struct {
		cmd, message string
	}{
		{"sbu", `Unknown command "sbu". Did you mean sub?`},
		{"pbu", `Unknown command "pbu". Did you mean pub?`},
		{"topic", `Unknown command "topic". Did you mean topics?`},
		{"xyz", `Unknown command "xyz".`},
	} {
		want := tt.message + " Commands: " + commandList
		if got := unknownCommandText(tt.cmd); got != want {
			t.Errorf("unknownCommandText(%q) = %q, want %q", tt.cmd, got, want)
		}
	}
}

func TestStartupHintText(t *testing.T) {
	hint := startupHintText()
	for _, want := range []string{
		"two terminals and start the CLI in both with the same room ID",
		"In terminal 1, type 'sub news'",
		"In terminal 2, type 'pub news hello'",
		"Terminal 1 should show '[news] hello'",
		"help",
		"exit",
	} {
		if !strings.Contains(hint, want) {
			t.Errorf("startup hint %q does not contain %q", hint, want)
		}
	}
}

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

func TestValidateArgs(t *testing.T) {
	tests := []struct {
		line  string
		usage string
		ok    bool
	}{
		{"sub", "Usage: sub <topic>", false},
		{"sub t", "", true},
		{"pub", "Usage: pub <topic> <message>", false},
		{"pub t", "Usage: pub <topic> <message>", false},
		{"pub t   ", "Usage: pub <topic> <message>", false},
		{"pub t hello world", "", true},
		{"topics extra", "", true},
		{"help", "", true},
		{"bogus", "", true},
	}
	for _, tt := range tests {
		usage, ok := validateArgs(parseLine(tt.line))
		if usage != tt.usage || ok != tt.ok {
			t.Errorf("validateArgs(%q) = (%q, %v), want (%q, %v)", tt.line, usage, ok, tt.usage, tt.ok)
		}
	}
}
