package clientaction

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestNamesListsEveryAction holds Names, which the browser's union is
// generated from, to the Name constants this package declares: a constant
// left out could be declared on an element and the browser would not know it.
func TestNamesListsEveryAction(t *testing.T) {
	file, err := parser.ParseFile(token.NewFileSet(), "clientaction.go", nil, 0)
	require.NoError(t, err)
	var declared []Name
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.CONST {
			continue
		}
		for _, spec := range gen.Specs {
			value := spec.(*ast.ValueSpec)
			if ident, ok := value.Type.(*ast.Ident); !ok || ident.Name != "Name" {
				continue
			}
			lit, err := strconv.Unquote(value.Values[0].(*ast.BasicLit).Value)
			require.NoError(t, err)
			declared = append(declared, Name(lit))
		}
	}
	assert.Equal(t, declared, Names)
}

func TestAttributes(t *testing.T) {
	assert.Equal(t, "close-dialog reload-on-label-change", Attributes(CloseDialog, ReloadOnLabelChange)[Attribute])
}
