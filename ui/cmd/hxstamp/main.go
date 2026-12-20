// hxstamp stamps what templ generates: it rewrites the call templ writes for
// every attribute spread, templ.RenderAttributes, to hxnonce.RenderAttributes
// (ui/hxnonce), so a spread that carries htmx attributes also carries the
// response's CSP nonce, and hx-csp processes the element.
//
//	hxstamp [-check] [dir ...]
//
// stamps every generated file under each dir, the working directory when none
// is named. With -check it writes nothing: it lists the files that need
// stamping and exits 1 when there are any, for a build to find out whether a
// generator rewrote a file after it was stamped. Each place that generates templates runs it right after, from this
// checkout's source: the line after every //go:generate templ generate, the
// dev loop before each build (app/dev/srv.sh), and Storybook's dev script.
// Running it from source, not from a binary on PATH, is what keeps another
// checkout's tools from deciding whether this one's templates are stamped.
//
// A second run over a stamped file changes nothing. A generated file with a
// spread but not the import line templ writes fails the run: templ's output
// has changed shape, and the rewrite has to change with it.
package main

import (
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/cockroachdb/errors"
)

const (
	templSpread = "templ.RenderAttributes("
	nonceSpread = "hxnonce.RenderAttributes("
	templImport = "import \"github.com/a-h/templ\"\n"
	nonceImport = "import hxnonce \"github.com/housecat-inc/scratch/ui/hxnonce\"\n"
)

func main() {
	check := flag.Bool("check", false, "list the files that need stamping and exit 1 when there are any, writing nothing")
	flag.Parse()
	dirs := flag.Args()
	if len(dirs) == 0 {
		dirs = []string{"."}
	}
	var unstamped []string
	for _, dir := range dirs {
		found, err := stamp(dir, !*check)
		if err != nil {
			fmt.Fprintf(os.Stderr, "hxstamp: %+v\n", err)
			os.Exit(1)
		}
		unstamped = append(unstamped, found...)
	}
	if *check && len(unstamped) > 0 {
		fmt.Fprintf(os.Stderr, "hxstamp: %d generated files need stamping:\n  %s\n", len(unstamped), strings.Join(unstamped, "\n  "))
		os.Exit(1)
	}
}

// stamp finds every generated file under root that needs stamping, and
// rewrites each when write is set. It returns the files it found.
func stamp(root string, write bool) ([]string, error) {
	var found []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if name := d.Name(); name == "node_modules" || name == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, "_templ.go") {
			return nil
		}
		source, err := os.ReadFile(path)
		if err != nil {
			return errors.Wrapf(err, "read %s", path)
		}
		stamped, err := stampSource(string(source))
		if err != nil {
			return errors.Wrapf(err, "stamp %s", path)
		}
		if stamped == string(source) {
			return nil
		}
		found = append(found, path)
		if !write {
			return nil
		}
		return errors.Wrapf(os.WriteFile(path, []byte(stamped), 0o644), "write %s", path)
	})
	return found, err
}

func stampSource(source string) (string, error) {
	if !strings.Contains(source, templSpread) {
		return source, nil
	}
	if !strings.Contains(source, templImport) {
		return "", errors.New("generated file has spreads but not templ's import line; templ's output has changed")
	}
	source = strings.ReplaceAll(source, templSpread, nonceSpread)
	return strings.Replace(source, templImport, templImport+nonceImport, 1), nil
}
