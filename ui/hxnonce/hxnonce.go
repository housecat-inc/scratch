// Package hxnonce stamps the response's CSP nonce on the htmx elements the
// server's templates render. hx-csp processes an htmx element only when its
// hx-nonce equals the page's nonce, so an element no template stamped is
// inert, whoever put it in the page.
//
// A tag that spreads an attribute map is stamped without its template saying
// so: ui/cmd/hxstamp, which runs after every generate, rewrites the call
// templ generates for every spread, templ.RenderAttributes, to
// RenderAttributes here. A tag that writes hx-
// attributes itself spreads utils.HxNonce(ctx) beside them.
package hxnonce

import (
	"context"
	"io"
	"strings"

	"github.com/a-h/templ"
)

// RenderAttributes is templ.RenderAttributes for a spread on a page with a
// nonce: when the attributes include an hx- attribute and no hx-nonce, it
// writes hx-nonce first. Only attributes a template spreads reach it, never
// the text of templ.Raw content, which is what keeps injected markup
// unstamped.
func RenderAttributes(ctx context.Context, w io.Writer, attributes templ.Attributer) error {
	if nonce := templ.GetNonce(ctx); nonce != "" && needsNonce(attributes) {
		if _, err := io.WriteString(w, ` hx-nonce="`+templ.EscapeString(nonce)+`"`); err != nil {
			return err
		}
	}
	return templ.RenderAttributes(ctx, w, attributes)
}

func needsNonce(attributes templ.Attributer) bool {
	htmx := false
	for _, item := range attributes.Items() {
		if item.Key == "hx-nonce" {
			return false
		}
		htmx = htmx || strings.HasPrefix(item.Key, "hx-")
	}
	return htmx
}
