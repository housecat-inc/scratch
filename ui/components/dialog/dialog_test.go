package dialog

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDialogOpen(t *testing.T) {
	tests := []struct {
		_name string
		in    Props
		out   bool
	}{
		{_name: "a dialog drawn open says so to dialog.ts", in: Props{ID: "d", Open: true}, out: true},
		{_name: "any other waits for its trigger", in: Props{ID: "d"}, out: false},
	}
	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			var buf bytes.Buffer
			require.New(t).NoError(Dialog(tt.in).Render(context.Background(), &buf))
			assert.New(t).Equal(tt.out, strings.Contains(buf.String(), "data-open-on-insert"))
		})
	}
}
