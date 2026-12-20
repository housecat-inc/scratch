package main

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerate(t *testing.T) {
	src, err := generate(map[string][]string{
		"a-arrow": {"Font   Size"},
		"mail":    {"email", "Heart Rate", "email", "  "},
		"no-tags": {},
	}, "1.2.3")
	require.NoError(t, err)
	got := string(src)
	assert.Contains(t, got, `const TagsVersion = "1.2.3"`)
	assert.Regexp(t, `"mail":\s+"email heart-rate",`, got)
	assert.Regexp(t, `"a-arrow":\s+"font-size",`, got)
	assert.NotContains(t, got, "no-tags")
	assert.Less(t, strings.Index(got, `"a-arrow"`), strings.Index(got, `"mail"`), "names are sorted")
}
