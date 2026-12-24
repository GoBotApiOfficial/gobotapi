package parser

import (
	"fmt"
	"github.com/GoBotApiOfficial/gobotapi/types"
	"html"
	"unicode/utf16"
)

func Parse(data string, entities []types.MessageEntity) string {
	text := utf16.Encode([]rune(data))
	openingTags := make([]string, len(text))
	closingTags := make([]string, len(text))
	for _, entity := range entities {
		name := HtmlTag(entity.Type)
		if len(name) == 0 {
			continue
		}
		start := entity.Offset
		if start < 0 || start >= len(text) || entity.Length <= 0 {
			continue
		}
		end := min(start+entity.Length, len(text)) - 1
		var startTag, endTag string
		switch name {
		case "a":
			if entity.User != nil {
				startTag = fmt.Sprintf("<%s href='tg://user?id=%d'>", name, entity.User.ID)
			} else {
				startTag = fmt.Sprintf("<%s href='%s'>", name, html.EscapeString(entity.URL))
			}
			endTag = fmt.Sprintf("</%s>", name)
		case "expandable_blockquote":
			startTag = "<blockquote expandable>"
			endTag = "</blockquote>"
		case "tg-emoji":
			startTag = fmt.Sprintf("<%s emoji-id=\"%s\">", name, entity.CustomEmojiID)
			endTag = fmt.Sprintf("</%s>", name)
		case "tg-time":
			startTag = fmt.Sprintf("<%s unix=\"%d\"", name, entity.UnixTime)
			if entity.DateTimeFormat != "" {
				startTag = fmt.Sprintf("%s format=\"%s\"", startTag, html.EscapeString(entity.DateTimeFormat))
			}
			startTag += ">"
			endTag = fmt.Sprintf("</%s>", name)
		default:
			startTag = fmt.Sprintf("<%s>", name)
			endTag = fmt.Sprintf("</%s>", name)
			if len(entity.Language) > 0 {
				startTag += fmt.Sprintf("<code class=\"language-%s\">", html.EscapeString(entity.Language))
				endTag = "</code>" + endTag
			}
		}
		openingTags[start] += startTag
		closingTags[end] = endTag + closingTags[end]
	}
	var newText []uint16
	for i, t := range text {
		newText = append(newText, utf16.Encode([]rune(openingTags[i]))...)
		if t == 38 {
			newText = append(newText, utf16.Encode([]rune("&amp;"))...)
		} else if t == 60 {
			newText = append(newText, utf16.Encode([]rune("&lt;"))...)
		} else if t == 62 {
			newText = append(newText, utf16.Encode([]rune("&gt;"))...)
		} else {
			newText = append(newText, t)
		}
		newText = append(newText, utf16.Encode([]rune(closingTags[i]))...)
	}
	return string(utf16.Decode(newText))
}
