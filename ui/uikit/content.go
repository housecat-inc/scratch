package uikit

import (
	"strings"

	"github.com/a-h/templ"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// Content renders HTML the app did not build -- a note, a research answer, a
// workflow result, a draft's body -- as the browser would build it inside a
// <div>, written out again. What reaches the page is balanced: a stray end
// tag is dropped rather than closing the element around the content, and a
// tag or quote left open at the end is dropped rather than swallowing the
// markup after it. So content cannot leave the hx-ignore element it sits in,
// or turn the app's own markup that follows into its attributes. The tree is
// the one a browser would build from the original, so a reader sees the same
// thing.
//
// Render content through this, never templ.Raw, and inside an element that
// carries hx-ignore (TestContentRawHTMLIsHTMXIgnored holds both).
func Content(content string) templ.Component {
	return templ.Raw(wellFormed(content))
}

func wellFormed(content string) string {
	if content == "" {
		return ""
	}
	nodes, err := html.ParseFragment(strings.NewReader(content), &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div})
	if err != nil {
		return templ.EscapeString(content)
	}
	var out strings.Builder
	for _, node := range nodes {
		if err := html.Render(&out, node); err != nil {
			return templ.EscapeString(content)
		}
	}
	return out.String()
}
