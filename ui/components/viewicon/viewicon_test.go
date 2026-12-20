package viewicon_test

import (
	"bytes"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/housecat-inc/scratch/ui/components/viewicon"
	"github.com/housecat-inc/scratch/ui/icons"
)

func render(t *testing.T, c templ.Component) string {
	t.Helper()
	var buf bytes.Buffer
	require.NoError(t, c.Render(t.Context(), &buf))
	return buf.String()
}

func TestViewIcon(t *testing.T) {
	fallback := render(t, icons.Render(icons.MailSearch, icons.Props{Size: 20}))
	rocket := render(t, icons.RenderLucide("rocket", icons.Props{Size: 20}))
	require.NotEmpty(t, fallback)
	require.NotEqual(t, fallback, rocket)

	tests := []struct {
		_name string
		in    viewicon.Props
		want  string
	}{
		{_name: "nothing stored draws the fallback", in: viewicon.Props{Fallback: icons.MailSearch, Size: 20}, want: fallback},
		{_name: "a stored Lucide icon", in: viewicon.Props{Fallback: icons.MailSearch, Icon: "lucide:rocket", Size: 20}, want: rocket},
		{_name: "a vanished Lucide name draws the fallback", in: viewicon.Props{Fallback: icons.MailSearch, Icon: "lucide:nope-not-an-icon", Size: 20}, want: fallback},
		{_name: "an unknown kind draws the fallback", in: viewicon.Props{Fallback: icons.MailSearch, Icon: "text:AB", Size: 20}, want: fallback},
	}
	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			assert.Equal(t, tt.want, render(t, viewicon.ViewIcon(tt.in)))
		})
	}
}

func TestViewIconPassesClass(t *testing.T) {
	assert.Equal(t,
		render(t, icons.RenderLucide("rocket", icons.Props{Class: "text-primary", Size: 16})),
		render(t, viewicon.ViewIcon(viewicon.Props{Class: "text-primary", Icon: "lucide:rocket", Size: 16})),
	)
}
