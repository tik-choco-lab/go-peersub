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
		{"", nil},
		{"   ", nil},
		{"SUB  news", []string{"sub", "news"}},
		{"Help", []string{"help"}},
		{"peers", []string{"peers"}},
		{"quit", []string{"exit"}},
		{"QUIT", []string{"exit"}},
		{"pub News Hello", []string{"pub", "News", "Hello"}},
		{"pub news  hello   world", []string{"pub", "news", "hello   world"}},
		{"pub\tnews\thello\tworld", []string{"pub", "news", "hello\tworld"}},
	}
	for _, tt := range tests {
		t.Run(tt.line, func(t *testing.T) {
			if got := parseLine(tt.line); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("parseLine(%q) = %q, want %q", tt.line, got, tt.want)
			}
		})
	}
}

func TestPeersResultText(t *testing.T) {
	for _, tt := range []struct {
		count int
		want  string
	}{
		{0, "0 peers connected: start the second terminal in the same room, or see help pub"},
		{1, "1 peer connected"},
		{3, "3 peers connected"},
	} {
		t.Run(tt.want, func(t *testing.T) {
			if got := peersResultText(func() int { return tt.count }); got != tt.want {
				t.Errorf("peers output = %q, want %q", got, tt.want)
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
	const fullList = "Commands: sub <topic>, pub <topic> <message>, topics, peers, help, exit, quit"
	for _, tt := range []struct {
		line, want string
	}{
		{"help", fullList},
		{"help sub", "Usage: sub <topic>\nExample: sub news"},
		{"help pees", `Unknown command "pees". Did you mean help peers? ` + fullList},
		{"help pbu", `Unknown command "pbu". Did you mean help pub? ` + fullList},
		{"help ub", `Unknown command "ub". Did you mean help sub, help pub? ` + fullList},
		{"help xyzzy", `Unknown command "xyzzy". ` + fullList},
	} {
		t.Run(tt.line, func(t *testing.T) {
			if got := english.helpText(parseLine(tt.line)[1:]); got != tt.want {
				t.Errorf("help output = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestLocalizedHelpSuggestions(t *testing.T) {
	for _, tt := range []struct {
		name     string
		language cliLanguage
		typo     string
		unknown  string
	}{
		{"Japanese", japanese, `不明なコマンド "pbu" です。「help pub」のことですか？`, `不明なコマンド "xyzzy" です。`},
		{"Simplified Chinese", simplifiedChinese, `未知命令 "pbu"。你是想输入“help pub”吗？`, `未知命令 "xyzzy"。`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			commandListSuffix := " " + tt.language.commands + commandList
			for _, command := range []struct{ line, message string }{
				{"help pbu", tt.typo},
				{"help xyzzy", tt.unknown},
			} {
				want := command.message + commandListSuffix
				if got := tt.language.helpText(parseLine(command.line)[1:]); got != want {
					t.Errorf("%s = %q, want %q", command.line, got, want)
				}
			}
		})
	}
}

func TestEditDistance(t *testing.T) {
	for _, tt := range []struct {
		input, command string
		want           int
	}{
		{"pub", "pub", 0},
		{"", "pub", 3},
		{"pub", "", 3},
		{"pbu", "pub", 2},
	} {
		if got := editDistance(tt.input, tt.command); got != tt.want {
			t.Errorf("editDistance(%q, %q) = %d, want %d", tt.input, tt.command, got, tt.want)
		}
	}
}

func TestUnknownCommandText(t *testing.T) {
	for _, tt := range []struct {
		cmd, message string
	}{
		{"sbu", `Unknown command "sbu". Did you mean sub?`},
		{"qiut", `Unknown command "qiut". Did you mean quit?`},
		{"quiit", `Unknown command "quiit". Did you mean quit?`},
		{"pbu", `Unknown command "pbu". Did you mean pub?`},
		{"topic", `Unknown command "topic". Did you mean topics?`},
		{"xyz", `Unknown command "xyz".`},
		{"ub", `Unknown command "ub". Did you mean sub <topic>, pub <topic> <message>?`},
		{"topcis", `Unknown command "topcis". Did you mean topics?`},
		{"zzzzzz", `Unknown command "zzzzzz".`},
	} {
		want := tt.message + " Commands: " + commandList
		if got := english.unknownCommandText(tt.cmd, ""); got != want {
			t.Errorf("unknownCommandText(%q) = %q, want %q", tt.cmd, got, want)
		}
	}
}

func TestStartupHintText(t *testing.T) {
	hint := english.startupHintText()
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
		usage, ok := english.validateArgs(parseLine(tt.line))
		if usage != tt.usage || ok != tt.ok {
			t.Errorf("validateArgs(%q) = (%q, %v), want (%q, %v)", tt.line, usage, ok, tt.usage, tt.ok)
		}
	}
}

func TestLocalizedWalkthroughAndHelp(t *testing.T) {
	for _, tt := range []struct {
		name                  string
		env                   map[string]string
		hint, commands        string
		usage, example        string
		room, topic, receiver string
	}{
		{"default", nil, "Open two terminals", "Commands: ", "Usage: ", "Example: ", "same room ID", "same topic", "receiving terminal"},
		{"Japanese override", map[string]string{"PEERSUB_LANG": "ja", "LC_ALL": "zh_CN.UTF-8"}, "ターミナルを2つ開き", "コマンド: ", "使い方: ", "例: ", "同じルームID", "同じトピック", "受信側のターミナル"},
		{"Chinese locale", map[string]string{"LC_MESSAGES": "zh_CN.UTF-8", "LANG": "ja_JP.UTF-8"}, "打开两个终端", "命令: ", "用法: ", "示例: ", "相同的房间 ID", "相同的主题", "接收端"},
		{"Japanese locale", map[string]string{"LANG": "ja_JP.UTF-8"}, "ターミナルを2つ開き", "コマンド: ", "使い方: ", "例: ", "同じルームID", "同じトピック", "受信側のターミナル"},
		{"Chinese override", map[string]string{"PEERSUB_LANG": "zh-Hans"}, "打开两个终端", "命令: ", "用法: ", "示例: ", "相同的房间 ID", "相同的主题", "接收端"},
		{"unsupported override", map[string]string{"PEERSUB_LANG": "fr", "LANG": "ja"}, "Open two terminals", "Commands: ", "Usage: ", "Example: ", "same room ID", "same topic", "receiving terminal"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			language := selectLanguage(func(key string) string { return tt.env[key] })
			hint := language.startupHintText()
			for _, want := range []string{tt.hint, "sub news", "pub news hello", "[news] hello"} {
				if !strings.Contains(hint, want) {
					t.Errorf("walkthrough %q is missing %q", hint, want)
				}
			}
			if got, want := language.helpText(nil), tt.commands+commandList; got != want {
				t.Errorf("command list = %q, want %q", got, want)
			}
			for _, command := range []struct{ name, usage, example string }{
				{"sub", "sub <topic>", "sub news"},
				{"pub", "pub <topic> <message>", "pub news hello"},
				{"topics", "topics", "topics"},
				{"peers", "peers", "peers"},
				{"help", "help [command]", "help pub"},
				{"exit", "exit", "exit"},
				{"quit", "quit", "quit"},
			} {
				want := tt.usage + command.usage + "\n" + tt.example + command.example
				if command.name == "pub" {
					want += "\n\n" + language.pubChecklist
				} else if command.name == "peers" {
					want += "\n\n" + language.peersHelp
				}
				got := language.helpText(parseLine("help " + command.name)[1:])
				if command.name == "pub" {
					for _, check := range []string{tt.room, tt.topic, tt.receiver, "sub <topic>"} {
						if !strings.Contains(got, check) {
							t.Errorf("help pub %q is missing %q", got, check)
						}
					}
				}
				if got != want {
					t.Errorf("help %s = %q, want %q", command.name, got, want)
				}
				if _, ok := language.validateArgs(parseLine(command.example)); !ok {
					t.Errorf("example %q failed validation", command.example)
				}
			}
		})
	}
}
