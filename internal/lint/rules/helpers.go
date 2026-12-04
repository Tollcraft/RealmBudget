package rules

import (
	"go/ast"
	"go/token"

	"github.com/Tollcraft/RealmBudget/internal/lint"
)

// packageVars maps a package-level variable to its type expression, including
// a composite literal's type for `var x = []T{}` and `var x = map[K]V{}`.
func packageVars(f *ast.File) map[string]ast.Expr {
	vars := map[string]ast.Expr{}
	for _, decl := range f.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.VAR {
			continue
		}
		for _, spec := range gen.Specs {
			value, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			typ := value.Type
			if typ == nil && len(value.Values) == 1 {
				if literal, ok := value.Values[0].(*ast.CompositeLit); ok {
					typ = literal.Type
				}
			}
			for _, name := range value.Names {
				vars[name.Name] = typ
			}
		}
	}
	return vars
}

func isMap(typ ast.Expr) bool {
	_, ok := typ.(*ast.MapType)
	return ok
}

func isSlice(typ ast.Expr) bool {
	_, ok := typ.(*ast.ArrayType)
	return ok
}

func isCollection(typ ast.Expr) bool {
	return isMap(typ) || isSlice(typ)
}

// eachFunc calls fn for every function with a body, with the file's
// package-level variables.
func eachFunc(f *ast.File, fn func(*ast.FuncDecl, map[string]ast.Expr)) {
	vars := packageVars(f)
	for _, decl := range f.Decls {
		fnDecl, ok := decl.(*ast.FuncDecl)
		if !ok || fnDecl.Body == nil {
			continue
		}
		fn(fnDecl, vars)
	}
}

func finding(fset *token.FileSet, node ast.Node, rule, message, fix string) lint.Finding {
	return lint.Finding{
		Rule:    rule,
		Line:    fset.Position(node.Pos()).Line,
		Message: message,
		Fix:     fix,
	}
}
