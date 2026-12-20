package empty

import (
	"bytes"
	"context"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/housecat-inc/scratch/ui/icons"
)

func TestEmpty(t *testing.T) {
	tests := []struct {
		_name    string
		in       Props
		contains []string
		notIn    []string
	}{
		{
			_name:    "the default size draws its icon over the text and action",
			in:       Props{Action: templ.Raw(`<a data-test-new></a>`), Description: "Add the people you work with.", Icon: icons.Users, Title: "No contacts yet"},
			contains: []string{`data-size="default"`, `py-12`, `data-slot="empty-icon"`, `<p data-slot="empty-title" class="type-body-200-medium text-foreground">No contacts yet</p>`, `data-slot="empty-action"`, `data-test-new`},
		},
		{
			_name:    "a compact one leaves the icon out",
			in:       Props{Icon: icons.Users, Size: SizeCompact, Title: "No runs yet"},
			contains: []string{`data-size="compact"`, `py-6`},
			notIn:    []string{`empty-icon`, `empty-description`, `empty-action`},
		},
	}
	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			var buf bytes.Buffer
			require.NoError(t, Empty(tt.in).Render(context.Background(), &buf))
			for _, want := range tt.contains {
				assert.Contains(t, buf.String(), want)
			}
			for _, unwanted := range tt.notIn {
				assert.NotContains(t, buf.String(), unwanted)
			}
		})
	}
}
