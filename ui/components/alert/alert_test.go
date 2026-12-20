package alert

import (
	"bytes"
	"context"
	"io"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/housecat-inc/scratch/ui/icons"
)

func TestAlert(t *testing.T) {
	text := func(s string) templ.Component {
		return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
			_, err := io.WriteString(w, s)
			return err
		})
	}
	tests := []struct {
		_name    string
		in       templ.Component
		contains []string
		notIn    []string
	}{
		{
			_name:    "renders an alert role with the default look",
			in:       Alert(),
			contains: []string{`role="alert"`, `data-slot="alert"`, "bg-card", "text-card-foreground", "type-body-200", "grid-cols-[0_minmax(0,1fr)]"},
			notIn:    []string{"text-sm", "<svg", "text-destructive"},
		},
		{
			_name:    "destructive colours the alert and its description",
			in:       Alert(Props{Variant: VariantDestructive}),
			contains: []string{"text-destructive", "*:data-[slot=alert-description]:text-destructive/90"},
			notIn:    []string{"text-card-foreground"},
		},
		{
			_name:    "an icon draws in the leading column",
			in:       Alert(Props{Icon: icons.Delete}),
			contains: []string{"<svg", "grid-cols-[1rem_minmax(0,1fr)]", "gap-x-3", "size-4"},
			notIn:    []string{"grid-cols-[0_minmax(0,1fr)]"},
		},
		{
			_name:    "caller class, id and attributes land on the alert",
			in:       Alert(Props{Attributes: templ.Attributes{"aria-live": "polite"}, Class: "rounded-none px-2", ID: "confirm"}),
			contains: []string{`id="confirm"`, `aria-live="polite"`, "rounded-none", "px-2"},
			notIn:    []string{"squircle-lg", "px-4"},
		},
		{
			_name:    "title uses body medium type",
			in:       Title(TitleProps{Class: "line-clamp-2"}),
			contains: []string{`data-slot="alert-title"`, "type-body-200-medium", "line-clamp-2"},
			notIn:    []string{"font-medium", "tracking-tight", "line-clamp-1"},
		},
		{
			_name:    "description uses body type in the muted colour",
			in:       Description(),
			contains: []string{`data-slot="alert-description"`, "type-body-200", "text-muted-foreground", "col-start-2"},
			notIn:    []string{"text-sm"},
		},
		{
			_name:    "actions sit in the text column and wrap",
			in:       Actions(ActionsProps{Class: "justify-end"}),
			contains: []string{`data-slot="alert-actions"`, "col-start-2", "flex-wrap", "justify-end", "text-foreground"},
		},
		{
			_name: "children render inside the alert",
			in: templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
				return Alert().Render(templ.WithChildren(ctx, text("Heads up")), w)
			}),
			contains: []string{">Heads up</div>"},
		},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			r := require.New(t)
			var buf bytes.Buffer
			r.NoError(tt.in.Render(context.Background(), &buf))
			out := buf.String()
			for _, want := range tt.contains {
				a.Contains(out, want)
			}
			for _, not := range tt.notIn {
				a.NotContains(out, not)
			}
		})
	}
}

func TestAlertRole(t *testing.T) {
	tests := []struct {
		_name   string
		variant Variant
		role    string
	}{
		{_name: "default interrupts", variant: VariantDefault, role: `role="alert"`},
		{_name: "destructive interrupts", variant: VariantDestructive, role: `role="alert"`},
		{_name: "info waits its turn", variant: VariantInfo, role: `role="status"`},
		{_name: "success waits its turn", variant: VariantSuccess, role: `role="status"`},
		{_name: "warning waits its turn", variant: VariantWarning, role: `role="status"`},
	}
	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			var buf bytes.Buffer
			require.NoError(t, Alert(Props{Variant: tt.variant}).Render(context.Background(), &buf))
			assert.Contains(t, buf.String(), tt.role)
		})
	}
}
