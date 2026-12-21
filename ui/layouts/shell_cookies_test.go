package layouts

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestShellCookiesScript(t *testing.T) {
	var buf bytes.Buffer
	require.NoError(t, ShellCookiesScript().Render(context.Background(), &buf))
	assert.Equal(t, `<script id="shell-cookies" type="application/json">{"chat_last":"hc_shell_chat_last","nav_sections":"hc_shell_nav_sections","sidebar":"hc_shell_sidebar"}`+"\n</script>", buf.String())
}

// TestShellCookiesIDInShellPrefs pins the id ui/dom/shellprefs.ts reads the
// names from to ShellCookiesID. The module drops its writes when it finds no
// script, so a rename on one side alone would stop every preference saving
// without anything failing.
func TestShellCookiesIDInShellPrefs(t *testing.T) {
	src, err := os.ReadFile(filepath.Join("..", "dom", "shellprefs.ts"))
	require.NoError(t, err)
	assert.Contains(t, string(src), `getElementById("`+ShellCookiesID+`")`)
}
