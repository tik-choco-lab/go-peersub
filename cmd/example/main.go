package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/tik-choco-lab/go-peersub/pkg/peersub"
)

// parseLine splits an input line into a command and up to two arguments.
// It returns nil for a blank or whitespace-only line.
func parseLine(line string) []string {
	line = strings.TrimSpace(line)
	if line == "" {
		return nil
	}
	return strings.SplitN(line, " ", 3)
}

// commandList is the list of valid commands shown in help and error output.
const commandList = "sub <topic>, pub <topic> <message>, help, exit"

// helpText returns the text printed by the help command.
func helpText() string {
	return "Commands: " + commandList
}

// unknownCommandText returns the message printed for an unrecognized command.
func unknownCommandText(cmd string) string {
	return fmt.Sprintf("Unknown command %q. Commands: %s", cmd, commandList)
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
	fmt.Println("Type 'sub <topic>' to subscribe, 'pub <topic> <message>' to publish, 'help' for commands, or 'exit' to quit.")

	client.Subscribe("chat", func(data []byte) {
		fmt.Printf("\r[CHAT] %s\n> ", string(data))
	})

	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("> ")
	for scanner.Scan() {
		parts := parseLine(scanner.Text())
		if parts == nil {
			fmt.Print("> ")
			continue
		}

		cmd := parts[0]
		switch cmd {
		case "exit", "quit":
			return
		case "help":
			fmt.Println(helpText())
		case "sub":
			if len(parts) < 2 {
				fmt.Println("Usage: sub <topic>")
				continue
			}
			topic := parts[1]
			client.Subscribe(topic, func(data []byte) {
				fmt.Printf("\r[%s] %s\n> ", topic, string(data))
			})
			fmt.Printf("Subscribed to %s\n", topic)
		case "pub":
			if len(parts) < 3 {
				fmt.Println("Usage: pub <topic> <message>")
				continue
			}
			topic := parts[1]
			msg := parts[2]
			client.Publish(topic, []byte(msg))
		default:
			fmt.Println(unknownCommandText(cmd))
		}
		fmt.Print("> ")
	}
}
