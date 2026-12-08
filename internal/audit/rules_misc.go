package audit

import (
	"go/ast"
	"regexp"
	"strings"
)

const anyThreshold = 8

var nolintRe = regexp.MustCompile(`//\s*nolint(:[\w,-]+)?\s*(//\s*\S.*)?$`)

// scanComments flags suppressions without a stated reason.
func (v *visitor) scanComments(file *ast.File) {
	for _, cg := range file.Comments {
		for _, c := range cg.List {
			if strings.Contains(c.Text, "nolint") && strings.HasPrefix(strings.TrimSpace(strings.TrimPrefix(c.Text, "//")), "nolint") {
				if !nolintRe.MatchString(c.Text) || !strings.Contains(c.Text[strings.Index(c.Text, "nolint")+6:], "//") {
					v.add("NOLINT_NO_REASON", SevWarn, v.fset.Position(c.Pos()).Line,
						"//nolint needs a reason: //nolint:rule // why")
				}
			}
		}
	}
}

// isTypePosition approximates whether an identifier is used as a type.
func (v *visitor) isTypePosition() bool {
	if len(v.stack) < 2 {
		return false
	}
	switch v.stack[len(v.stack)-2].(type) {
	case *ast.Field, *ast.ArrayType, *ast.MapType, *ast.StarExpr, *ast.TypeSpec, *ast.ValueSpec, *ast.IndexExpr, *ast.Ellipsis:
		return true
	}
	return false
}
