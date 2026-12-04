package main

import (
	"fmt"
	"strings"
)

type cliLanguage struct {
	walkthrough string
	commands    string
	usage       string
	example     string
	unknown     string
	suggestion  string
}

var english = cliLanguage{
	walkthrough: `Open two terminals and start the CLI in both with the same room ID.
In terminal 1, type '%s'.
In terminal 2, type '%s'.
Terminal 1 should show '[news] hello'.
Type 'help' for all commands or 'exit' to quit.`,
	commands:   "Commands: ",
	usage:      "Usage: ",
	example:    "Example: ",
	unknown:    "Unknown command %q.",
	suggestion: " Did you mean %s?",
}

var japanese = cliLanguage{
	walkthrough: `ターミナルを2つ開き、両方で同じルームIDを指定してCLIを起動してください。
1つ目のターミナルで「%s」と入力してください。
2つ目のターミナルで「%s」と入力してください。
1つ目のターミナルに「[news] hello」と表示されます。
コマンド一覧を表示するには「help」、終了するには「exit」と入力してください。`,
	commands:   "コマンド: ",
	usage:      "使い方: ",
	example:    "例: ",
	unknown:    "不明なコマンド %q です。",
	suggestion: "「%s」のことですか？",
}

var simplifiedChinese = cliLanguage{
	walkthrough: `打开两个终端，使用相同的房间 ID 分别启动 CLI。
在第一个终端中输入“%s”。
在第二个终端中输入“%s”。
第一个终端应显示“[news] hello”。
输入“help”查看所有命令，或输入“exit”退出。`,
	commands:   "命令: ",
	usage:      "用法: ",
	example:    "示例: ",
	unknown:    "未知命令 %q。",
	suggestion: "你是想输入“%s”吗？",
}

// selectLanguage uses PEERSUB_LANG before the standard locale variables.
func selectLanguage(getenv func(string) string) cliLanguage {
	for _, key := range [...]string{"PEERSUB_LANG", "LC_ALL", "LC_MESSAGES", "LANG"} {
		locale := strings.ToLower(strings.TrimSpace(getenv(key)))
		if locale == "" {
			continue
		}
		locale, _, _ = strings.Cut(locale, ".")
		locale, _, _ = strings.Cut(locale, "@")
		locale = strings.ReplaceAll(locale, "_", "-")
		switch {
		case locale == "ja" || strings.HasPrefix(locale, "ja-"):
			return japanese
		case locale == "zh", locale == "zh-cn", locale == "zh-sg", locale == "zh-hans", strings.HasPrefix(locale, "zh-hans-"):
			return simplifiedChinese
		default:
			return english
		}
	}
	return english
}

func (language cliLanguage) startupHintText() string {
	return fmt.Sprintf(language.walkthrough, commandHelp["sub"].example, commandHelp["pub"].example)
}

func (language cliLanguage) helpText(args []string) string {
	if len(args) == 0 {
		return language.commands + commandList
	}
	if entry, ok := commandHelp[strings.ToLower(args[0])]; ok {
		return language.usage + entry.usage + "\n" + language.example + entry.example
	}
	return language.unknownCommandText(args[0], "help ")
}
