package uikit

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWellFormed(t *testing.T) {
	tests := []struct {
		_name string
		in    string
		out   string
	}{
		{_name: "empty", in: "", out: ""},
		{_name: "well-formed content is unchanged", in: `<p>Hi <b>there</b></p><ul><li>one</li></ul>`, out: `<p>Hi <b>there</b></p><ul><li>one</li></ul>`},
		{_name: "a stray end tag cannot close the wrapper", in: `<p>a</p></div><button hx-on:click="x()">b</button>`, out: `<p>a</p><button hx-on:click="x()">b</button>`},
		{_name: "an open element is closed", in: `<div><span>a`, out: `<div><span>a</span></div>`},
		{_name: "a tag left open at the end is dropped", in: `<p>a</p><div hx-get="/x" hx-trigger="load" x="`, out: `<p>a</p>`},
		{_name: "an unterminated tag is dropped", in: `<p>a</p><div hx-get="/x"`, out: `<p>a</p>`},
		{_name: "an open comment cannot hide what follows", in: `<p>a</p><!-- open`, out: `<p>a</p><!-- open-->`},
		{_name: "document tags inside content are dropped", in: `<html><body><p>a</p></body></html>`, out: `<p>a</p>`},
		{_name: "text is escaped as text", in: `a < b & c`, out: `a &lt; b &amp; c`},
		{_name: "style and its text are kept", in: `<style>.a > b { color: red }</style><div class="a"><b>x</b></div>`, out: `<style>.a > b { color: red }</style><div class="a"><b>x</b></div>`},
	}
	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			assert.Equal(t, tt.out, wellFormed(tt.in))
		})
	}
}
