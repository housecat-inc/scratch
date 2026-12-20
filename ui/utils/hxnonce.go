package utils

import (
	"context"

	"github.com/a-h/templ"
)

// HxNonce is the hx-nonce attribute for a tag whose template writes hx-
// attributes itself: the response's CSP nonce, which hx-csp requires on every
// htmx element before it processes one, so htmx ignores markup the server did
// not stamp. Spread it beside the attributes: <a { utils.HxNonce(ctx)... }
// hx-get=...>. With no nonce in ctx it is nothing, so a page served without a
// CSP nonce gets no htmx behaviour.
//
// A tag that only spreads an attribute map needs nothing: the spread stamps
// itself when the map carries htmx attributes (ui/hxnonce). The nonce is never
// added by rewriting a response, which would stamp injected markup too, and
// never as hx-nonce:inherited, which trusts everything inside the element.
func HxNonce(ctx context.Context) templ.Attributes {
	nonce := templ.GetNonce(ctx)
	if nonce == "" {
		return nil
	}
	return templ.Attributes{"hx-nonce": nonce}
}
