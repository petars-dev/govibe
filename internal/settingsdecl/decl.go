// Package settingsdecl identifies literal config declarations for static tools.
package settingsdecl

import (
	"go/ast"
	"go/token"
	"strconv"
)

// Read returns a setting's path, environment name and Go type, without reading its value.
func Read(call *ast.CallExpr, imports map[string]string, framework string) (string, string, string) {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || len(call.Args) < 2 {
		return "", "", ""
	}
	id, ok := sel.X.(*ast.Ident)
	if !ok || imports[id.Name] != framework+"/config" {
		return "", "", ""
	}
	var typ string
	switch sel.Sel.Name {
	case "String", "RequiredString":
		typ = "string"
	case "Bool":
		typ = "bool"
	case "Float64":
		typ = "float64"
	case "Int":
		typ = "int"
	default:
		return "", "", ""
	}
	str := func(arg ast.Expr) string {
		if lit, ok := arg.(*ast.BasicLit); ok && lit.Kind == token.STRING {
			s, _ := strconv.Unquote(lit.Value)
			return s
		}
		return ""
	}
	return str(call.Args[0]), str(call.Args[1]), typ
}
