package avatar

import (
	"bytes"
	"context"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAvatar(t *testing.T) {
	tests := []struct {
		_name    string
		in       Props
		contains []string
		notIn    []string
	}{
		{
			_name: "shows the initials of the name in a small tinted circle",
			in:    Props{Email: "noah@housecat.com", Name: "Noah Klink"},
			contains: []string{
				`data-slot="avatar"`,
				`data-tone="` + toneName("Noah Klink", "noah@housecat.com") + `"`,
				`data-variant="tone"`,
				`role="img"`,
				`aria-label="Noah Klink"`,
				`data-slot="tooltip-popup">Noah Klink</span>`,
				`h-8`,
				`w-8`,
				`type-body-100-medium`,
				`bg-avatar-`,
				`data-slot="avatar-initial">NK</span>`,
			},
			notIn: []string{`<img`, `aria-hidden`},
		},
		{
			_name:    "falls back to the email when there is no name and hides the decorative disc",
			in:       Props{Email: "chris.klink@example.com", Name: " "},
			contains: []string{`data-slot="avatar-initial">CK</span>`, `aria-hidden="true"`},
			notIn:    []string{`data-slot="tooltip"`, `role="img"`, `aria-label`},
		},
		{
			_name:    "a decorative avatar keeps the name's initials and tone but has no tooltip and is hidden",
			in:       Props{Decorative: true, Email: "ada@example.com", Name: "Ada Lovelace"},
			contains: []string{`data-slot="avatar-initial">AL</span>`, `data-tone="` + toneName("Ada Lovelace", "ada@example.com") + `"`, `aria-hidden="true"`},
			notIn:    []string{`data-slot="tooltip"`, `role="img"`, `aria-label`, "Ada Lovelace"},
		},
		{
			_name:    "takes one letter from each separate name part",
			in:       Props{FirstName: "Ludwig", LastName: "van Beethoven"},
			contains: []string{`data-slot="avatar-initial">LV</span>`, `data-slot="tooltip-popup">Ludwig van Beethoven</span>`, `aria-label="Ludwig van Beethoven"`},
		},
		{
			_name:    "reads a lone name part like a lone name",
			in:       Props{FirstName: "Noah"},
			contains: []string{`data-slot="avatar-initial">No</span>`},
		},
		{
			_name:    "prefers the separate parts over the full name for initials but labels with the name",
			in:       Props{FirstName: "Imogen", LastName: "Paws", Name: "Imogen Paws (Alleycat)"},
			contains: []string{`data-slot="avatar-initial">IP</span>`, `data-slot="tooltip-popup">Imogen Paws (Alleycat)</span>`, `aria-label="Imogen Paws (Alleycat)"`},
		},
		{
			_name:    "shows the initials it is given",
			in:       Props{Initials: "HC", Name: "Housecat"},
			contains: []string{`data-slot="avatar-initial">HC</span>`, `data-slot="tooltip-popup">Housecat</span>`},
		},
		{
			_name:    "has no tooltip without a name",
			in:       Props{Email: "ops@example.com"},
			contains: []string{`data-slot="avatar-initial">op</span>`, `aria-hidden="true"`},
			notIn:    []string{`data-slot="tooltip"`, `role="img"`},
		},
		{
			_name:    "falls back to the email when the name has no letters",
			in:       Props{Email: "noah@housecat.com", Name: "-"},
			contains: []string{`data-slot="avatar-initial">no</span>`},
		},
		{
			_name:    "falls back to a question mark when there is nothing",
			in:       Props{},
			contains: []string{`data-slot="avatar-initial">?</span>`},
		},
		{
			_name:    "shows the photo instead of the initial",
			in:       Props{ImageURL: "https://example.com/noah.png", Name: "Noah"},
			contains: []string{`<img src="https://example.com/noah.png" alt="" class="h-full w-full object-cover" data-slot="avatar-image">`, `role="img"`, `aria-label="Noah"`},
			notIn:    []string{`avatar-initial`},
		},
		{
			_name:    "paints the logged-in user in the brand green",
			in:       Props{Email: "imogen@alleycat.biz", Name: "Imogen Paws", Variant: VariantBrand},
			contains: []string{`data-variant="brand"`, `data-tone="brand"`, `bg-primary`, `text-primary-foreground`, `>IP</span>`},
			notIn:    []string{`bg-avatar-`},
		},
		{
			_name:    "grows to the medium size",
			in:       Props{Email: "noah@housecat.com", Size: SizeMd},
			contains: []string{`h-10`, `w-10`, `type-body-200-medium`},
			notIn:    []string{`h-8`, `type-body-100-medium`},
		},
		{
			_name:    "grows to the large size",
			in:       Props{Email: "noah@housecat.com", Size: SizeLg},
			contains: []string{`h-16`, `w-16`, `type-title-300`},
			notIn:    []string{`h-8`, `type-body-100-medium`},
		},
		{
			_name:    "puts class on the tooltip wrapper and attributes on the disc",
			in:       Props{Attributes: templ.Attributes{"data-x": "1"}, Class: "col-start-1", Name: "Noah"},
			contains: []string{`data-x="1"`, `col-start-1`, `data-slot="tooltip"`},
		},
		{
			_name:    "puts class on the disc when there is no tooltip",
			in:       Props{Class: "col-start-1", Email: "noah@housecat.com"},
			contains: []string{`col-start-1`},
			notIn:    []string{`data-slot="tooltip"`},
		},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			r := require.New(t)
			var buf bytes.Buffer
			r.NoError(Avatar(tt.in).Render(context.Background(), &buf))
			for _, want := range tt.contains {
				a.Contains(buf.String(), want)
			}
			for _, unwanted := range tt.notIn {
				a.NotContains(buf.String(), unwanted)
			}
		})
	}
}

func toneName(name, email string) string {
	return tones[ToneIndex(name, email)].Name
}

func TestToneIndex(t *testing.T) {
	tests := []struct {
		_name string
		email string
		name  string
		out   int
	}{
		{_name: "email is the key when present", email: "Noah@Housecat.com", name: "Someone Else", out: ToneIndex("", "noah@housecat.com")},
		{_name: "name stands in without an email", name: "Noah", out: ToneIndex("noah", "")},
		{_name: "nothing lands on the first tone", out: 0},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			out := ToneIndex(tt.name, tt.email)
			a.Equal(tt.out, out)
			a.Less(out, len(tones))
		})
	}
}

func TestTonesCoverEveryPerson(t *testing.T) {
	a := assert.New(t)
	seen := map[int]bool{}
	for _, email := range []string{"a@x", "b@x", "c@x", "d@x", "e@x", "f@x", "g@x", "h@x", "i@x", "j@x", "k@x", "l@x"} {
		seen[ToneIndex("", email)] = true
	}
	a.Len(seen, len(tones))
}
