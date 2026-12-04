package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"sort"
	"strings"
	"unicode"

	"github.com/tik-choco-lab/go-peersub/pkg/peersub"
)

// parseLine splits an input line into a command and up to two arguments.
// It lowercases the command and treats quit as an alias for exit.
// The command and topic are separated by any run of whitespace; the rest of
// the line after the topic is kept as-is as the message.
// It returns nil for a blank or whitespace-only line.
func parseLine(line string) []string {
	rest := strings.TrimSpace(line)
	if rest == "" {
		return nil
	}
	var parts []string
	for len(parts) < 2 && rest != "" {
		var field string
		field, rest = nextField(rest)
		parts = append(parts, field)
	}
	if rest != "" {
		parts = append(parts, rest)
	}
	parts[0] = strings.ToLower(parts[0])
	if parts[0] == "quit" {
		parts[0] = "exit"
	}
	return parts
}

// nextField returns the first whitespace-delimited field of s and the
// remainder with leading whitespace removed.
func nextField(s string) (field, rest string) {
	i := strings.IndexFunc(s, unicode.IsSpace)
	if i < 0 {
		return s, ""
	}
	return s[:i], strings.TrimLeftFunc(s[i:], unicode.IsSpace)
}

// commandList is the list of valid commands shown in help and error output.
const commandList = "sub <topic>, pub <topic> <message>, topics, help, exit, quit"

var commandHelp = map[string]struct {
	usage   string
	example string
}{
	"sub":    {"Usage: sub <topic>", "sub news"},
	"pub":    {"Usage: pub <topic> <message>", "pub news hello"},
	"topics": {"Usage: topics", "topics"},
	"help":   {"Usage: help [command]", "help pub"},
	"exit":   {"Usage: exit", "exit"},
	"quit":   {"Usage: quit", "quit"},
}

// helpText returns the text printed by the help command.
func helpText(args []string) string {
	if len(args) > 0 {
		if entry, ok := commandHelp[strings.ToLower(args[0])]; ok {
			return entry.usage + "\nExample: " + entry.example
		}
		return unknownCommandTextWithPrefix(args[0], "help ")
	}
	return "Commands: " + commandList
}

// startupHintText returns the getting-started hint printed after joining a room.
func startupHintText() string {
	return "Open two terminals and start the CLI in both with the same room ID.\n" +
		"In terminal 1, type 'sub news'.\n" +
		"In terminal 2, type 'pub news hello'.\n" +
		"Terminal 1 should show '[news] hello'.\n" +
		"Type 'help' for all commands or 'exit' to quit."
}

// unknownCommandText returns the message printed for an unrecognized command.
func unknownCommandText(cmd string) string {
	return unknownCommandTextWithPrefix(cmd, "")
}

func unknownCommandTextWithPrefix(cmd, suggestionPrefix string) string {
	const maxDistance = 2
	closest, bestDistance := "", maxDistance+1
	target := strings.ToLower(cmd)
	for _, candidate := range [...]string{"sub", "pub", "topics", "help", "exit"} {
		if distance := editDistance(target, candidate); distance < bestDistance {
			closest, bestDistance = candidate, distance
		}
	}
	message := fmt.Sprintf("Unknown command %q.", cmd)
	if closest != "" {
		message += fmt.Sprintf(" Did you mean %s%s?", suggestionPrefix, closest)
	}
	return message + " Commands: " + commandList
}

// editDistance counts the fewest character insertions, deletions, or replacements.
func editDistance(input, command string) int {
	// Command names are ASCII. Keep one row of distances to their prefixes.
	row := make([]int, len(command)+1)
	for j := range row {
		row[j] = j
	}
	for _, char := range input {
		diagonal := row[0]
		row[0]++
		for j := 1; j < len(row); j++ {
			cost := 0
			if char != rune(command[j-1]) {
				cost = 1
			}
			above := row[j]
			row[j] = min(above+1, row[j-1]+1, diagonal+cost)
			diagonal = above
		}
	}
	return row[len(command)]
}

// validateArgs checks that a parsed command has the arguments it needs.
// It returns a usage line and false when required arguments are missing.
// Commands without required arguments, and unknown commands, are always ok.
func validateArgs(parts []string) (usage string, ok bool) {
	if len(parts) == 0 {
		return "", true
	}
	switch parts[0] {
	case "sub":
		if len(parts) < 2 || parts[1] == "" {
			return commandHelp["sub"].usage, false
		}
	case "pub":
		if len(parts) < 3 || parts[1] == "" || parts[2] == "" {
			return commandHelp["pub"].usage, false
		}
	}
	return "", true
}

func publishResultText(topic string, err error) string {
	if err != nil {
		return fmt.Sprintf("Error: could not publish to %s: %v. Check your connection and retry the pub command.", topic, err)
	}
	return fmt.Sprintf("Published to %s", topic)
}

func subscribeResultText(topic string, err error) string {
	if err != nil {
		return fmt.Sprintf("Error: could not subscribe to %s: %v. Check your connection and retry with 'sub %s'.", topic, err, topic)
	}
	return fmt.Sprintf("Subscribed to %s", topic)
}

type subscriptions map[string]struct{}

func (topics subscriptions) subscribe(topic string, register func() error) string {
	if _, exists := topics[topic]; exists {
		return fmt.Sprintf("Already subscribed to %s", topic)
	}
	err := register()
	if err == nil {
		topics[topic] = struct{}{}
	}
	return subscribeResultText(topic, err)
}

func (topics subscriptions) listText() string {
	if len(topics) == 0 {
		return "No active subscriptions. Use 'sub <topic>' to subscribe."
	}
	names := make([]string, 0, len(topics))
	for topic := range topics {
		names = append(names, topic)
	}
	sort.Strings(names)
	return "Subscribed topics: " + strings.Join(names, ", ")
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: go run ./cmd/example <room-id>")
		fmt.Fprintln(os.Stderr, "Example: go run ./cmd/example my-room")
		os.Exit(2)
	}
	roomID := os.Args[1]

	client, err := peersub.NewClient(roomID)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}
	defer client.Close()

	fmt.Printf("Joined room: %s\n", roomID)
	fmt.Println(startupHintText())

	topics := make(subscriptions)
	if err := client.Subscribe("chat", func(data []byte) {
		fmt.Printf("\r[CHAT] %s\n> ", string(data))
	}); err != nil {
		fmt.Println(subscribeResultText("chat", err))
	} else {
		topics["chat"] = struct{}{}
	}

	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("> ")
	for scanner.Scan() {
		parts := parseLine(scanner.Text())
		if parts == nil {
			fmt.Print("> ")
			continue
		}

		if usage, ok := validateArgs(parts); !ok {
			fmt.Println(usage)
			fmt.Print("> ")
			continue
		}

		cmd := parts[0]
		switch cmd {
		case "exit":
			return
		case "help":
			fmt.Println(helpText(parts[1:]))
		case "topics":
			fmt.Println(topics.listText())
		case "sub":
			topic := parts[1]
			fmt.Println(topics.subscribe(topic, func() error {
				return client.Subscribe(topic, func(data []byte) {
					fmt.Printf("\r[%s] %s\n> ", topic, string(data))
				})
			}))
		case "pub":
			topic := parts[1]
			msg := parts[2]
			err := client.Publish(topic, []byte(msg))
			fmt.Println(publishResultText(topic, err))
		default:
			fmt.Println(unknownCommandText(cmd))
		}
		fmt.Print("> ")
	}
}
