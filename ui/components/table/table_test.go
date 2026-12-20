package table

import (
	"bytes"
	"context"
	"io"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTable(t *testing.T) {
	tests := []struct {
		_name    string
		in       templ.Component
		contains []string
		notIn    []string
	}{
		{
			_name: "lets the outer scroller own both axes by default",
			in:    Table(),
			contains: []string{
				`data-slot="table-container"`, `relative`, `w-full`, `overflow-visible`,
				`data-slot="table"`,
			},
			notIn: []string{`id="`},
		},
		{
			_name:    "pins the nested header by default",
			in:       tableWithHeader(Props{}),
			contains: []string{`data-sticky-header`, `sticky`, `top-0`, `z-2`, `bg-background`, `before:squircle-t-md`},
			notIn:    []string{`overflow-x-auto`},
		},
		{
			_name:    "can disable sticky headers and scroll horizontally in place",
			in:       tableWithHeader(Props{DisableStickyHeader: true}),
			contains: []string{`overflow-x-auto`, `bg-muted/40`},
			notIn:    []string{`data-sticky-header`, `top-0`, `before:squircle-t-md`},
		},
		{
			_name: "passes id, class and attributes to the table",
			in:    Table(Props{Attributes: templ.Attributes{"data-x": "1"}, Class: "text-xs", ID: "people"}),
			contains: []string{
				`id="people"`,
				`text-xs`,
				`data-x="1"`,
			},
			notIn: []string{`text-sm`},
		},
		{
			_name: "marks a selected row through data-state",
			in:    Row(RowProps{Selected: true}),
			contains: []string{
				`data-slot="table-row"`,
				`data-state="selected"`,
				`data-[state=selected]:bg-muted`,
			},
		},
		{
			_name:    "leaves an unselected row without a state",
			in:       Row(),
			contains: []string{`data-slot="table-row"`},
			notIn:    []string{`data-state`},
		},
		{
			_name:    "keeps navigation attributes on the native row link",
			in:       RowLink(RowLinkProps{Attributes: templ.Attributes{"hx-get": "/files/report?_partial=1", "hx-push-url": "/files/report"}, Href: "/files/report", ID: "report"}),
			contains: []string{`<a`, `href="/files/report"`, `hx-get="/files/report?_partial=1"`, `hx-push-url="/files/report"`, `id="report"`, `data-slot="table-row-link"`},
			notIn:    []string{`onclick`, `tabindex`, `role=`},
		},
		{
			_name:    "sanitizes unsafe row link destinations",
			in:       RowLink(RowLinkProps{Href: "javascript:alert(1)"}),
			contains: []string{`href="about:invalid#TemplFailedSanitizationURL"`},
		},
		{
			_name:    "labels each section with its slot",
			in:       sections(),
			contains: []string{`data-slot="table-header"`, `data-slot="table-body"`, `data-slot="table-footer"`, `data-slot="table-head"`, `data-slot="table-cell"`},
		},
		{
			_name:    "frames the table in one squircle border",
			in:       Frame(FrameProps{Class: "w-64", ID: "people"}),
			contains: []string{`id="people"`, `data-slot="table-frame"`, `squircle-md`, `border`, `w-64`},
			notIn:    []string{`rounded-md`, `<caption`},
		},
		{
			_name:    "lets a head override its alignment",
			in:       Head(HeadProps{Class: "text-right"}),
			contains: []string{`text-right`},
			notIn:    []string{`text-left`},
		},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			r := require.New(t)
			var buf bytes.Buffer
			r.NoError(tt.in.Render(context.Background(), &buf))
			for _, want := range tt.contains {
				a.Contains(buf.String(), want)
			}
			for _, unwanted := range tt.notIn {
				a.NotContains(buf.String(), unwanted)
			}
		})
	}
}

func sections() templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		for _, c := range []templ.Component{Header(), Body(), Footer(), Head(), Cell()} {
			if err := c.Render(ctx, w); err != nil {
				return err
			}
		}
		return nil
	})
}

func tableWithHeader(props Props) templ.Component {
	return withTableChildren(Table(props), withTableChildren(Header(), withTableChildren(Row(), Head())))
}

func withTableChildren(parent, children templ.Component) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return parent.Render(templ.WithChildren(ctx, children), w)
	})
}
