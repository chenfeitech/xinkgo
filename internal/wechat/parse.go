package wechat

import (
	"strings"

	"github.com/egoist/mygo/ui/markdown/parser"
)

// html is the note as the preview's parser writes it. Since MyGo 0.11 the
// parser's tagfilter escapes raw <style> and <script> tags as text, which
// would leave what they hold in the article; write those tags back so
// styled can drop the pair, contents and all, as it did before.
func html(src string) string {
	return unescapeTags(parser.Parse(src).HTML(), "script", "style")
}

// unescapeTags writes back the '<' of a raw tag the tagfilter escaped,
// both the opening and the closing one, so styled can drop the pair as
// it did before the parser gained the filter.
func unescapeTags(body string, kinds ...string) string {
	var b strings.Builder
	for at := 0; at < len(body); {
		i := strings.Index(body[at:], "&lt;")
		if i < 0 {
			b.WriteString(body[at:])
			return b.String()
		}
		i += at
		b.WriteString(body[at:i])
		at = i + len("&lt;")
		if filteredTag(body[at:], kinds) {
			b.WriteByte('<')
		} else {
			b.WriteString("&lt;")
		}
	}
	return b.String()
}

// filteredTag reports whether s begins with the name of one of kinds,
// after the optional '/' of a closing tag, and then the end of the name
// as the parser's tagfilter reads it.
func filteredTag(s string, kinds []string) bool {
	if strings.HasPrefix(s, "/") {
		s = s[1:]
	}
	for _, tag := range kinds {
		if len(s) <= len(tag) || !strings.EqualFold(s[:len(tag)], tag) {
			continue
		}
		switch s[len(tag)] {
		case '>', ' ', '\t', '\n', '\v', '\f', '\r', '/':
			return true
		}
	}
	return false
}
