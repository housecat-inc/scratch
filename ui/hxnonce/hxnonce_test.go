package hxnonce

import (
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRenderAttributes(t *testing.T) {
	tests := []struct {
		_name string
		ctx   context.Context
		in    templ.Attributer
		out   string
	}{
		{_name: "htmx attributes get the nonce first", ctx: templ.WithNonce(context.Background(), "n0+/="), in: templ.OrderedAttributes{{Key: "hx-get", Value: "/x"}}, out: ` hx-nonce="n0+/=" hx-get="/x"`},
		{_name: "other attributes are left alone", ctx: templ.WithNonce(context.Background(), "n"), in: templ.Attributes{"class": "a"}, out: ` class="a"`},
		{_name: "a stamp already there is not doubled", ctx: templ.WithNonce(context.Background(), "n"), in: templ.OrderedAttributes{{Key: "hx-nonce", Value: "n"}, {Key: "hx-get", Value: "/x"}}, out: ` hx-nonce="n" hx-get="/x"`},
		{_name: "no nonce, no stamp", ctx: context.Background(), in: templ.Attributes{"hx-get": "/x"}, out: ` hx-get="/x"`},
		{_name: "no attributes", ctx: templ.WithNonce(context.Background(), "n"), in: templ.Attributes(nil), out: ``},
	}
	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			var out strings.Builder
			require.NoError(t, RenderAttributes(tt.ctx, &out, tt.in))
			assert.Equal(t, tt.out, out.String())
		})
	}
}
