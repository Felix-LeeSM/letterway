package store

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func TestWorldSQLIsolation(t *testing.T) {
	t.Parallel()
	// Matches private table identifiers in SQL literals without flagging Go comments or prose.
	forbidden := regexp.MustCompile(`(?i)\b(users|user_profiles|user_favourites|threads|letters|reply_jobs|reply_job_inputs|letter_photos|letter_notes|saved_notes|notifications|relationship_[a-z_]*)\b`)
	root := filepath.Join("..")
	fset := token.NewFileSet()
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		file, parseErr := parser.ParseFile(fset, path, nil, 0)
		if parseErr != nil {
			return parseErr
		}
		ast.Inspect(file, func(n ast.Node) bool {
			if expr, ok := n.(ast.Expr); ok {
				if val, folded := foldStringExpr(expr); folded {
					if strings.ContainsAny(val, " \n\t") {
						if match := forbidden.FindString(val); match != "" {
							t.Errorf("%s references private table %q in SQL literal", path, match)
						}
					}
					return false
				}
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatalf("walk world package: %v", err)
	}
}

func foldStringExpr(expr ast.Expr) (string, bool) {
	switch node := expr.(type) {
	case *ast.BasicLit:
		if node.Kind != token.STRING {
			return "", false
		}
		val, err := strconv.Unquote(node.Value)
		if err != nil {
			return "", false
		}
		return val, true
	case *ast.BinaryExpr:
		if node.Op != token.ADD {
			return "", false
		}
		left, lok := foldStringExpr(node.X)
		right, rok := foldStringExpr(node.Y)
		if lok && rok {
			return left + right, true
		}
		return "", false
	default:
		return "", false
	}
}
