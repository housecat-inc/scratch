package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const header = "package x\n\nimport \"github.com/a-h/templ\"\nimport templruntime \"github.com/a-h/templ/runtime\"\n"

func TestStampSource(t *testing.T) {
	tests := []struct {
		_name string
		in    string
		out   string
		err   bool
	}{
		{_name: "no spread is left alone", in: header + "var _ = templ.NopComponent\n", out: header + "var _ = templ.NopComponent\n"},
		{
			_name: "every spread is stamped and the package imported once",
			in:    header + "templ.RenderAttributes(ctx, b, a)\ntempl.RenderAttributes(ctx, b, c)\n",
			out:   "package x\n\nimport \"github.com/a-h/templ\"\nimport hxnonce \"github.com/housecat-inc/scratch/ui/hxnonce\"\nimport templruntime \"github.com/a-h/templ/runtime\"\nhxnonce.RenderAttributes(ctx, b, a)\nhxnonce.RenderAttributes(ctx, b, c)\n",
		},
		{_name: "a spread without templ's import line is an error", in: "package x\ntempl.RenderAttributes(ctx, b, a)\n", err: true},
	}
	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			out, err := stampSource(tt.in)
			a.Equal(tt.err, err != nil)
			a.Equal(tt.out, out)
			if err == nil {
				again, err := stampSource(out)
				a.NoError(err)
				a.Equal(out, again, "stamping twice changes nothing")
			}
		})
	}
}

func TestStampWalksGeneratedFilesOnly(t *testing.T) {
	r := require.New(t)
	a := assert.New(t)
	dir := t.TempDir()
	spread := header + "templ.RenderAttributes(ctx, b, a)\n"
	files := map[string]string{
		"a/a_templ.go":              spread,
		"a/b/b_templ.go":            spread,
		"a/plain.go":                spread,
		"node_modules/x/x_templ.go": spread,
	}
	for name, content := range files {
		r.NoError(os.MkdirAll(filepath.Join(dir, filepath.Dir(name)), 0o755))
		r.NoError(os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644))
	}
	found, err := stamp(dir, false)
	r.NoError(err)
	a.ElementsMatch([]string{filepath.Join(dir, "a/a_templ.go"), filepath.Join(dir, "a/b/b_templ.go")}, found, "a check finds the generated files outside node_modules")
	got, err := os.ReadFile(filepath.Join(dir, "a/a_templ.go"))
	r.NoError(err)
	a.Equal(spread, string(got), "a check writes nothing")
	found, err = stamp(dir, true)
	r.NoError(err)
	a.Len(found, 2)
	found, err = stamp(dir, false)
	r.NoError(err)
	a.Empty(found, "nothing is left to stamp")
	for name, stamped := range map[string]bool{"a/a_templ.go": true, "a/b/b_templ.go": true, "a/plain.go": false, "node_modules/x/x_templ.go": false} {
		got, err := os.ReadFile(filepath.Join(dir, name))
		r.NoError(err)
		a.Equal(stamped, string(got) != spread, name)
	}
}
