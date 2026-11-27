package tug

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestEachPackageHasAnExample holds each package an app imports to an
// example on pkg.go.dev, where the guide sends a reader for the detail:
// in its example_test.go, an external test package, as an app writes its
// code, so a package added later has one too. internal/ isn't on
// pkg.go.dev, examples/ are apps, and cmd/ is the CLI, which the guide
// has a page of.
func TestEachPackageHasAnExample(t *testing.T) {
	packages := 0
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return err
		}
		if path != "." {
			switch name := d.Name(); {
			case strings.HasPrefix(name, "."), name == "internal", name == "cmd", name == "examples", name == "testdata", name == "node_modules":
				return fs.SkipDir
			}
			if _, err := os.Stat(filepath.Join(path, "go.mod")); err == nil {
				return fs.SkipDir // a module of its own, as bench/ and site/ are
			}
		}
		files, err := filepath.Glob(filepath.Join(path, "*.go"))
		if err != nil {
			return err
		}
		if !hasCode(files) {
			return nil
		}
		packages++
		file := filepath.Join(path, "example_test.go")
		parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Errorf("%s has no example for pkg.go.dev: %v", path, err)
			return nil
		}
		if !strings.HasSuffix(parsed.Name.Name, "_test") {
			t.Errorf("%s is package %s, want the external test package %s_test, which has the exported API alone, as an app does", file, parsed.Name.Name, parsed.Name.Name)
		}
		if !hasExample(parsed) {
			t.Errorf("%s has no Example function", file)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if packages < 26 {
		t.Errorf("found %d packages, want the 26 there are at least: the walk missed some", packages)
	}
}

// hasCode reports whether files, a directory's .go files, have one that
// isn't a test's: the directory is a package.
func hasCode(files []string) bool {
	for _, f := range files {
		if !strings.HasSuffix(f, "_test.go") {
			return true
		}
	}
	return false
}

func hasExample(f *ast.File) bool {
	for _, decl := range f.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil && strings.HasPrefix(fn.Name.Name, "Example") {
			return true
		}
	}
	return false
}
