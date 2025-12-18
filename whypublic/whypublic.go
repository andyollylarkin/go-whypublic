package whypublic

import (
	"fmt"
	"go/ast"
	"go/printer"
	"go/token"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

const directive = "whypublic:"

// Analyzer reports exported struct fields that lack a // whypublic: justification comment.
var Analyzer = &analysis.Analyzer{
	Name:     "whypublic",
	Doc:      "checks that struct fields are not exported unless explicitly justified",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

type fieldTarget struct {
	node     ast.Node
	name     string
	exported bool
}

func run(pass *analysis.Pass) (interface{}, error) {
	insp := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	insp.Preorder([]ast.Node{(*ast.TypeSpec)(nil)}, func(n ast.Node) {
		ts := n.(*ast.TypeSpec)
		st, ok := ts.Type.(*ast.StructType)
		if !ok || st.Fields == nil {
			return
		}

		for _, field := range st.Fields.List {
			if hasWhyPublicDirective(field) {
				continue
			}

			for _, target := range exportedTargets(field) {
				if !target.exported {
					continue
				}

				pass.ReportRangef(target.node, "whypublic: struct %s has exported field %s without '// whypublic: ...' comment", ts.Name.Name, target.name)
			}
		}
	})

	return nil, nil
}

func hasWhyPublicDirective(field *ast.Field) bool {
	if commentGroupHasDirective(field.Doc) {
		return true
	}

	return commentGroupHasDirective(field.Comment)
}

func commentGroupHasDirective(group *ast.CommentGroup) bool {
	if group == nil {
		return false
	}

	for _, comment := range group.List {
		if strings.Contains(strings.ToLower(comment.Text), directive) {
			return true
		}
	}

	return false
}

func exportedTargets(field *ast.Field) []fieldTarget {
	if len(field.Names) > 0 {
		targets := make([]fieldTarget, 0, len(field.Names))
		for _, ident := range field.Names {
			targets = append(targets, fieldTarget{
				node:     ident,
				name:     ident.Name,
				exported: ident.IsExported(),
			})
		}
		return targets
	}

	name, exported := embeddedFieldName(field.Type)
	return []fieldTarget{{
		node:     field.Type,
		name:     name,
		exported: exported,
	}}
}

func embeddedFieldName(expr ast.Expr) (string, bool) {
	switch v := expr.(type) {
	case *ast.Ident:
		return v.Name, v.IsExported()
	case *ast.SelectorExpr:
		prefix := exprString(v.X)
		if prefix == "" {
			prefix = "?"
		}
		return fmt.Sprintf("%s.%s", prefix, v.Sel.Name), v.Sel.IsExported()
	case *ast.StarExpr:
		name, exported := embeddedFieldName(v.X)
		return "*" + name, exported
	default:
		return exprString(expr), false
	}
}

func exprString(expr ast.Expr) string {
	if expr == nil {
		return "<expr>"
	}
	var sb strings.Builder
	if err := printer.Fprint(&sb, token.NewFileSet(), expr); err != nil {
		return "<expr>"
	}
	return sb.String()
}
