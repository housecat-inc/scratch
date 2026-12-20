package icons

import (
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSuggestedLucide(t *testing.T) {
	a := assert.New(t)
	got := SuggestedLucide()
	a.Len(got, 63)
	seen := map[string]bool{}
	for _, name := range got {
		a.True(HasLucide(name), "%s is not a Lucide icon", name)
		a.False(seen[name], "%s is listed twice", name)
		seen[name] = true
	}
	a.Equal([]string{glyphs[Inbox], glyphs[Info], glyphs[Later]}, got[:3])
}

func TestSuggestedLucideIsACopy(t *testing.T) {
	first := SuggestedLucide()
	first[0] = "changed"
	assert.NotEqual(t, "changed", SuggestedLucide()[0])
}

func TestLucideRef(t *testing.T) {
	tests := []struct {
		_name string
		ref   string
		name  string
		ok    bool
	}{
		{_name: "known", ref: "lucide:mail", name: "mail", ok: true},
		{_name: "unknown name", ref: "lucide:nope-not-an-icon"},
		{_name: "no prefix", ref: "mail"},
		{_name: "empty name", ref: "lucide:"},
		{_name: "empty", ref: ""},
		{_name: "other kind", ref: "text:AB"},
	}
	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			name, ok := ParseLucideRef(tt.ref)
			assert.Equal(t, tt.ok, ok)
			assert.Equal(t, tt.name, name)
		})
	}
	assert.Equal(t, "lucide:mail", LucideRef("mail"))
}

func TestRenderLucide(t *testing.T) {
	assert.True(t, HasLucide("mail"))
	assert.False(t, HasLucide("nope-not-an-icon"))
	var sb strings.Builder
	require.NoError(t, RenderLucide("mail", Props{Size: 20}).Render(t.Context(), &sb))
	assert.Contains(t, sb.String(), "<svg")
	sb.Reset()
	require.NoError(t, RenderLucide("nope-not-an-icon").Render(t.Context(), &sb))
	assert.Empty(t, sb.String())
}

func TestSearchLucideEmptyQueryIsSuggested(t *testing.T) {
	for _, q := range []string{"", "   "} {
		out := SearchLucide(LucideSearchIn{Query: q})
		assert.Equal(t, SuggestedLucide(), out.Names)
		assert.False(t, out.More)
	}
}

func TestSearchLucideRanksByTier(t *testing.T) {
	a := assert.New(t)
	out := SearchLucide(LucideSearchIn{Limit: 10000, Query: "mail"})
	require.NotEmpty(t, out.Names)
	a.Equal("mail", out.Names[0])
	a.False(out.More)
	prev := -1
	var prevName string
	seen := map[string]bool{}
	for _, name := range out.Names {
		a.False(seen[name], "%s appears twice", name)
		seen[name] = true
		tier := lucideTier(name, "mail")
		a.GreaterOrEqual(tier, 0, "%s does not match", name)
		a.GreaterOrEqual(tier, prev, "%s ranks above %s", name, prevName)
		if tier == prev {
			a.Less(prevName, name, "%s should sort before %s inside its tier", prevName, name)
		}
		prev, prevName = tier, name
	}
}

func TestSearchLucideNormalizesTheQuery(t *testing.T) {
	a := assert.New(t)
	a.Equal(SearchLucide(LucideSearchIn{Query: "mail"}), SearchLucide(LucideSearchIn{Query: "  MAIL "}))
	out := SearchLucide(LucideSearchIn{Query: "Arrow  Right"})
	require.NotEmpty(t, out.Names)
	a.Equal("arrow-right", out.Names[0])
}

func TestSearchLucideCapsTheQuery(t *testing.T) {
	a := assert.New(t)
	a.Len([]rune(normalizeLucideQuery(strings.Repeat("é", 100))), 40)
	out := SearchLucide(LucideSearchIn{Query: strings.Repeat("a", 500)})
	a.Empty(out.Names)
	a.False(out.More)
}

func TestSearchLucidePages(t *testing.T) {
	a := assert.New(t)
	all := SearchLucide(LucideSearchIn{Limit: 10000, Query: "arrow"}).Names
	require.Greater(t, len(all), 25)
	var paged []string
	offset := 0
	for range 100 {
		out := SearchLucide(LucideSearchIn{Limit: 10, Offset: offset, Query: "arrow"})
		a.LessOrEqual(len(out.Names), 10)
		paged = append(paged, out.Names...)
		if !out.More {
			break
		}
		offset += len(out.Names)
	}
	a.Equal(all, paged)
	a.False(slices.ContainsFunc(paged, func(s string) bool { return s == "" }))
}

func TestSearchLucideDefaultsAndBounds(t *testing.T) {
	a := assert.New(t)
	out := SearchLucide(LucideSearchIn{Query: "arrow"})
	a.Len(out.Names, LucidePageSize)
	a.True(out.More)
	past := SearchLucide(LucideSearchIn{Offset: 100000, Query: "arrow"})
	a.NotNil(past.Names)
	a.Empty(past.Names)
	a.False(past.More)
	a.Equal(SearchLucide(LucideSearchIn{Query: "arrow"}), SearchLucide(LucideSearchIn{Offset: -5, Query: "arrow"}))
}

func TestSearchLucideMatchesTags(t *testing.T) {
	tests := []struct {
		_name string
		query string
		want  string
	}{
		{_name: "a one-word tag", query: "email", want: "mail"},
		{_name: "another tag", query: "launch", want: "rocket"},
		{_name: "a tag is matched case-insensitively", query: "TICK", want: "check"},
		{_name: "a multi-word query meets a multi-word tag", query: "heart rate", want: "activity"},
		{_name: "the start of a tag", query: "wheelch", want: "accessibility"},
	}
	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			out := SearchLucide(LucideSearchIn{Limit: 10000, Query: tt.query})
			assert.Contains(t, out.Names, tt.want)
		})
	}
}

func TestLucideTier(t *testing.T) {
	tests := []struct {
		_name string
		name  string
		query string
		tier  int
	}{
		{_name: "exact name", name: "mail", query: "mail", tier: tierNameExact},
		{_name: "name prefix", name: "mail-open", query: "mail", tier: tierNamePrefix},
		{_name: "name word", name: "arrow-up-from-line", query: "up", tier: tierNameWord},
		{_name: "exact tag", name: "mail", query: "email", tier: tierTagExact},
		{_name: "tag word start", name: "activity", query: "rate", tier: tierTagWord},
		{_name: "tag prefix", name: "activity", query: "heart-rate", tier: tierTagWord},
		{_name: "name substring ranks last", name: "mail", query: "ail", tier: tierNameSubstring},
		{_name: "no match", name: "mail", query: "nope", tier: -1},
		{_name: "a tag is not matched mid-word", name: "activity", query: "rat-mon", tier: -1},
		{_name: "a name word beats the icon's own exact tag", name: "badge-check", query: "check", tier: tierNameWord},
	}
	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			assert.Equal(t, tt.tier, lucideTier(tt.name, tt.query))
		})
	}
}

func TestSearchLucideNameMatchesRankAboveTagOnlyMatches(t *testing.T) {
	out := SearchLucide(LucideSearchIn{Limit: 10000, Query: "heart"})
	require.NotEmpty(t, out.Names)
	lastName, firstTagOnly := -1, -1
	for i, name := range out.Names {
		switch lucideTier(name, "heart") {
		case tierNameExact, tierNamePrefix, tierNameWord:
			lastName = i
		case tierTagExact, tierTagWord:
			if firstTagOnly < 0 {
				firstTagOnly = i
			}
		}
	}
	require.GreaterOrEqual(t, firstTagOnly, 0, "some icon matches only by tag")
	assert.Less(t, lastName, firstTagOnly)
}
