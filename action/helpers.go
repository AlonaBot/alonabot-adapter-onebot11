package action

import (
	_ "embed"
	"errors"
	"fmt"
	"strings"

	"github.com/AlonaBot/AlonaBot/contracts/i18n"
	msg "github.com/AlonaBot/AlonaBot/sdk/message"
)

// diagnosticPackage 保留词典错误中原有的包名。
const diagnosticPackage = "client"

//go:embed i18n/en-US.json
var actionEnglishJSON []byte

//go:embed i18n/zh-CN.json
var actionChineseJSON []byte

// ButtonsText 显式将按钮标签与 URL 转成文本，回调按钮沿用默认中文提示。
func ButtonsText(buttons msg.ButtonsSegment) msg.TextSegment {
	callbackNote := actionText("buttons.callback_unavailable")
	var rows []string
	for _, row := range buttons.Rows {
		var labels []string
		for _, button := range row {
			label := button.Label
			if button.URL != "" {
				label += " (" + button.URL + ")"
			} else {
				label += callbackNote
			}
			labels = append(labels, label)
		}
		rows = append(rows, strings.Join(labels, "  "))
	}
	return msg.TextSegment{Text: strings.Join(rows, "\n")}
}

// actionText 从本包双语词典读取动作声明和按钮提示的默认中文文案。
func actionText(key string) string {
	catalog, problems := i18n.Parse(map[string][]byte{
		"en-US.json": actionEnglishJSON,
		"zh-CN.json": actionChineseJSON,
	})
	if len(problems) != 0 {
		var failures []error
		for _, problem := range problems {
			failures = append(failures, fmt.Errorf("parse "+diagnosticPackage+"/i18n/%s %s: %s", problem.File, problem.Key, problem.Message))
		}
		panic(errors.Join(failures...))
	}
	text, err := catalog.Format([]string{"zh-CN"}, key, nil)
	if err != nil {
		panic(fmt.Errorf("format "+diagnosticPackage+"/i18n/zh-CN.json: %w", err))
	}
	return text
}

// SplitSentences 一次性按句末标点或换行切分，连接结果与原文逐字符相同。
func SplitSentences(text string) []string {
	var out []string
	start := 0
	for index, char := range text {
		if strings.ContainsRune("。！？!?；;\n", char) {
			end := index + len(string(char))
			out = append(out, text[start:end])
			start = end
		}
	}
	if start < len(text) {
		out = append(out, text[start:])
	}
	return out
}
