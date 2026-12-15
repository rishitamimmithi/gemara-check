package coverage

import (
	"path"
	"path/filepath"
	"strconv"
	"strings"

	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/ast/astutil"
	"cuelang.org/go/cue/format"
	"cuelang.org/go/cue/load"
	"cuelang.org/go/cue/token"
)

// Change describes one way to loosen one schema rule.
type Change struct {
	Kind string // for example "optional" or "drop-rule"
	File string
	Line int
	Text string // the rule before the change, shortened
}

// walker visits the syntax tree of the schema and numbers every possible
// change. It applies only the change whose number is target. With target -1 it
// applies none and just lists them.
type walker struct {
	target int
	found  []Change
}

// listChanges returns every possible change without applying any.
func listChanges(files []*ast.File) []Change {
	w := &walker{target: -1}
	w.walk(files)
	return w.found
}

// applyChange applies change number target and returns the new file contents.
func applyChange(files []*ast.File, target int) (map[string]load.Source, error) {
	w := &walker{target: target}
	w.walk(files)

	changed := map[string]load.Source{}
	for _, file := range files {
		if err := removeUnusedImports(file); err != nil {
			return nil, err
		}
		text, err := format.Node(file)
		if err != nil {
			return nil, err
		}
		changed[file.Filename] = load.FromBytes(text)
	}
	return changed, nil
}

// hit records a possible change and reports whether it is the one to apply.
func (w *walker) hit(kind string, node ast.Node) bool {
	w.found = append(w.found, Change{
		Kind: kind,
		File: filepath.Base(node.Pos().Filename()),
		Line: node.Pos().Line(),
		Text: shortText(node),
	})
	return len(w.found)-1 == w.target
}

// walk visits every node. Returning false from the function skips the nodes
// inside the current one.
func (w *walker) walk(files []*ast.File) {
	for _, file := range files {
		removeComments(file)
		astutil.Apply(file, func(c astutil.Cursor) bool {
			switch node := c.Node().(type) {
			case *ast.Attribute, *ast.ImportDecl:
				return false
			case *ast.StructLit:
				w.visitStruct(node)
			case *ast.Field:
				return w.visitField(node)
			case *ast.ListLit:
				w.visitList(node)
			case *ast.UnaryExpr:
				return w.visitUnary(c, node)
			case *ast.BinaryExpr:
				return w.visitBinary(c, node)
			}
			return true
		}, nil)
	}
}

// visitStruct handles drop-rule: remove a "for" or "if" block.
func (w *walker) visitStruct(node *ast.StructLit) {
	var kept []ast.Decl
	for _, decl := range node.Elts {
		if rule, ok := decl.(*ast.Comprehension); ok && w.hit("drop-rule", rule) {
			continue
		}
		kept = append(kept, decl)
	}
	node.Elts = kept
}

// visitField handles optional (title: becomes title?:) and drop-hidden (a
// hidden check such as _validIds also accepts anything).
func (w *walker) visitField(node *ast.Field) bool {
	name, _, _ := ast.LabelName(node.Label)
	if alias, ok := node.Label.(*ast.Alias); ok {
		name = shortText(alias.Expr)
	}
	switch {
	case name == "" || strings.HasPrefix(name, "#"):
		// Definitions and computed names are not rules on their own.
		return true
	case strings.HasPrefix(name, "_"):
		if w.hit("drop-hidden", node) {
			// (old) | _ accepts anything. Keeping the old expression means the
			// names it uses still count as used, so the schema still compiles.
			node.Value = &ast.BinaryExpr{X: &ast.ParenExpr{X: node.Value}, Op: token.OR, Y: ast.NewIdent("_")}
			return false
		}
	case node.Constraint == token.ILLEGAL:
		// ILLEGAL is the zero value. Here it means no ? or ! after the name.
		if w.hit("optional", node) {
			node.Constraint = token.OPTION
		}
	}
	return true
}

// visitList handles allow-empty: [T, ...T] becomes [...T].
func (w *walker) visitList(node *ast.ListLit) {
	if len(node.Elts) != 2 {
		return
	}
	if _, ok := node.Elts[1].(*ast.Ellipsis); ok && w.hit("allow-empty", node) {
		node.Elts = node.Elts[1:]
	}
}

// visitUnary handles drop-regex (=~"..." becomes string) and drop-bound (>=1
// becomes number).
func (w *walker) visitUnary(c astutil.Cursor, node *ast.UnaryExpr) bool {
	switch node.Op {
	case token.MAT, token.NMAT: // =~ and !~
		if w.hit("drop-regex", node) {
			c.Replace(ast.NewIdent("string"))
			return false
		}
	case token.GEQ, token.LEQ: // >= and <=
		if w.hit("drop-bound", node) {
			c.Replace(ast.NewIdent("number"))
			return false
		}
	}
	return true
}

// visitBinary handles open-enum: "a" | "b" becomes string. CUE stores
// "a" | "b" | "c" as nested pairs, so only the outermost pair counts.
func (w *walker) visitBinary(c astutil.Cursor, node *ast.BinaryExpr) bool {
	if node.Op != token.OR {
		return true
	}
	if parent, ok := c.Parent().Node().(*ast.BinaryExpr); ok && parent.Op == token.OR {
		return true
	}
	if strings.Contains(shortText(node), `"`) && w.hit("open-enum", node) {
		c.Replace(ast.NewIdent("string"))
		return false
	}
	return true
}

// removeUnusedImports drops imports that a change left unused. CUE refuses to
// compile a file with an unused import.
func removeUnusedImports(file *ast.File) error {
	// A use of a package looks like list.Contains: a name, a dot, another name.
	used := map[string]bool{}
	ast.Walk(file, func(node ast.Node) bool {
		if selector, ok := node.(*ast.SelectorExpr); ok {
			if name, ok := selector.X.(*ast.Ident); ok {
				used[name.Name] = true
			}
		}
		return true
	}, nil)

	var kept []ast.Decl
	for _, decl := range file.Decls {
		if imports, ok := decl.(*ast.ImportDecl); ok {
			var specs []*ast.ImportSpec
			for _, spec := range imports.Specs {
				importPath, err := strconv.Unquote(spec.Path.Value)
				if err != nil {
					return err
				}
				name := path.Base(importPath)
				if spec.Name != nil {
					name = spec.Name.Name
				}
				if used[name] {
					specs = append(specs, spec)
				}
			}
			if len(specs) == 0 {
				continue
			}
			imports.Specs = specs
		}
		kept = append(kept, decl)
	}
	file.Decls = kept
	return nil
}

// removeComments deletes the comments, so only rules end up in the report.
func removeComments(file *ast.File) {
	ast.Walk(file, func(node ast.Node) bool {
		ast.SetComments(node, nil)
		return true
	}, nil)
}

// shortText returns the source of a node on one line, at most 110 characters.
func shortText(node ast.Node) string {
	// The formatter cannot print a for or if block on its own.
	if rule, ok := node.(*ast.Comprehension); ok {
		node = &ast.File{Decls: []ast.Decl{rule}}
	}
	source, err := format.Node(node)
	if err != nil {
		return "(could not print this rule)"
	}
	text := []rune(strings.Join(strings.Fields(string(source)), " "))
	if len(text) > 110 {
		return string(text[:110]) + "..."
	}
	return string(text)
}
