package consolizer

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

/*
tcellImportPrefix is the import path prefix of the tcell module and its packages.
*/
const tcellImportPrefix = "github.com/gdamore/tcell"

/*
ebitenImportPrefix is the import path prefix of the Ebiten module and its packages.
*/
const ebitenImportPrefix = "github.com/hajimehoshi/ebiten"

/*
allowedTcellImporters are the only non-test source files, relative to the module root, that may import tcell
directly: the tcell backend, and the deprecated root-package shim kept for source compatibility.
*/
var allowedTcellImporters = map[string]bool{
	"compat_tcell.go":                       true,
	"backend/tcellbackend/tcell_backend.go": true,
}

/*
tcellFreePackages are the packages whose whole dependency tree must be free of tcell, so a graphics program can use
them without pulling in a terminal library.
*/
var tcellFreePackages = []string{
	"./backend", "./backend/memorybackend", "./backend/conformance", "./constants", "./types", "./math", "./memory",
	"./recast", "./scrambler", "./stringformat",
}

/*
TestOnlyTheTcellBackendImportsTcell is a test which allows you to verify, by parsing the imports of every non-test Go
file in the module, that tcell is imported only by the tcell backend and the root package's compatibility shim, and
that nothing imports Ebiten. Examples, scripts, test data, and hidden directories are not part of the library and are
not checked.

Example:

	Expected inputs and outputs:
	    every .go file outside examples, scripts, test_data, and hidden directories, excluding _test.go files
	        -> only compat_tcell.go and backend/tcellbackend/tcell_backend.go import github.com/gdamore/tcell...
	        -> no file imports github.com/hajimehoshi/ebiten...
*/
func TestOnlyTheTcellBackendImportsTcell(test *testing.T) {
	excludedDirectories := map[string]bool{"examples": true, "scripts": true, "test_data": true}
	fileSet := token.NewFileSet()
	checkedFileCount := 0
	err := filepath.WalkDir(".", func(path string, entry fs.DirEntry, walkError error) error {
		if walkError != nil {
			return walkError
		}
		if entry.IsDir() {
			if path != "." && (strings.HasPrefix(entry.Name(), ".") || excludedDirectories[entry.Name()]) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		parsedFile, parseError := parser.ParseFile(fileSet, path, nil, parser.ImportsOnly)
		if parseError != nil {
			return parseError
		}
		checkedFileCount++
		relativePath := filepath.ToSlash(path)
		for _, importSpec := range parsedFile.Imports {
			importPath, unquoteError := strconv.Unquote(importSpec.Path.Value)
			if unquoteError != nil {
				return unquoteError
			}
			if strings.HasPrefix(importPath, tcellImportPrefix) && !allowedTcellImporters[relativePath] {
				test.Errorf("%s imports %s; only the tcell backend may import tcell", relativePath, importPath)
			}
			if strings.HasPrefix(importPath, ebitenImportPrefix) {
				test.Errorf("%s imports %s; consolizer must not depend on Ebiten", relativePath, importPath)
			}
		}
		return nil
	})
	if err != nil {
		test.Fatalf("could not read the module's source files: %v", err)
	}
	if checkedFileCount == 0 {
		test.Fatalf("no source files were checked; the test is not running from the module root")
	}
}

/*
TestCorePackagesHaveNoTcellDependency is a test which allows you to verify with go list -deps that the backend,
memory backend, conformance, constants, types, and helper packages do not depend on tcell, even indirectly.

Example:

	Expected inputs and outputs:
	    go list -deps ./backend ./constants ./types ... -> no package path starting with github.com/gdamore/tcell
*/
func TestCorePackagesHaveNoTcellDependency(test *testing.T) {
	goTool, err := exec.LookPath("go")
	if err != nil {
		test.Skip("the go tool is not on the PATH, so dependencies cannot be listed")
	}
	for _, packagePath := range tcellFreePackages {
		output, listError := exec.Command(goTool, "list", "-deps", packagePath).CombinedOutput()
		if listError != nil {
			test.Fatalf("go list -deps %s failed: %v\n%s", packagePath, listError, output)
		}
		for _, dependency := range strings.Fields(string(output)) {
			if strings.HasPrefix(dependency, tcellImportPrefix) {
				test.Errorf("%s depends on %s", packagePath, dependency)
			}
		}
	}
}
