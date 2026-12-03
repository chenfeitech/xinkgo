package wechat

import (
	"strings"
	"testing"
)

// TestUnescapeTags_theNotesOwnStyleAndScriptAreWholeTags checks the tags
// of a note's own making that the parser's tagfilter escaped: both of a
// pair are whole tags again, while a tag of another kind and a word that
// only looks like a tag stay as text.
func TestUnescapeTags_theNotesOwnStyleAndScriptAreWholeTags(t *testing.T) {
	got := unescapeTags("&lt;style>p{}&lt;/style>\n"+
		"&lt;SCRIPT>x()&lt;/SCRIPT>\n"+
		"&lt;iframe src=&quot;x&quot;>&lt;/iframe>\n"+
		"&lt;styleish> and &lt;scripted text", "script", "style")
	for _, want := range []string{
		"<style>p{}</style>", "<SCRIPT>x()</SCRIPT>",
		"&lt;iframe src=&quot;x&quot;>&lt;/iframe>",
		"&lt;styleish> and &lt;scripted text",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the tags are not %q in:\n%s", want, got)
		}
	}
}
