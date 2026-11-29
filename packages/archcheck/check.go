// Package archcheck enforces the clean-architecture import boundary for domain code.
package archcheck

import (
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
)

// Forbidden is the set of direct imports domain packages must not use.
var Forbidden = []string{
	"net/http",
	"database/sql",
	"github.com/gofiber/fiber",
	"github.com/jackc/pgx",
	"postren/packages/infrastructure",
	"postren/packages/adapter",
}

// Violation describes one forbidden import found in a Go source file.
type Violation struct {
	File   string
	Line   int
	Import string
}

func (v Violation) String() string {
	return fmt.Sprintf("%s:%d: import %q forbidden in domain", v.File, v.Line, v.Import)
}

// Check walks dir and reports direct imports from Forbidden. It uses only the
// standard library so no dependency is added to the module.
func Check(dir string) ([]Violation, error) {
	var violations []Violation
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if err != nil {
			return fmt.Errorf("parse %s: %w", path, err)
		}
		for _, spec := range file.Imports {
			importPath, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				importPath = strings.Trim(spec.Path.Value, "\"`")
			}
			for _, bad := range Forbidden {
				if importPath == bad || strings.HasPrefix(importPath, bad+"/") {
					violations = append(violations, Violation{
						File:   path,
						Line:   fset.Position(spec.Pos()).Line,
						Import: importPath,
					})
					break
				}
			}
		}
		return nil
	})
	return violations, err
}
