package lucide

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTagsMatchTheIconSet(t *testing.T) {
	assert.Equal(t, LucideVersion, TagsVersion, "regenerate the tags with cmd/lucidetags when the icons are upgraded")
	for name := range internalTags {
		assert.True(t, Has(name), "%s has tags but no glyph", name)
	}
	var untagged int
	for _, name := range Names() {
		if len(SearchTags(name)) == 0 {
			untagged++
		}
	}
	assert.Less(t, untagged, len(Names())/20, "most icons carry tags")
}

func TestSearchTags(t *testing.T) {
	assert.Contains(t, SearchTags("mail"), "email")
	assert.Contains(t, SearchTags("activity"), "heart-rate-monitor")
	assert.Empty(t, SearchTags("nope-not-an-icon"))
	for _, name := range Names() {
		for _, tag := range SearchTags(name) {
			assert.Equal(t, tag, normalize(tag), "%s: tag %q is not normalized", name, tag)
		}
	}
}

func normalize(tag string) string {
	return strings.Join(strings.Fields(strings.ToLower(tag)), "-")
}
