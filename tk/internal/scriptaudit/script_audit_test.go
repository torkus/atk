// Package scriptaudit holds a test that parses package `tk` and fails when a function places free text in a Tcl script.
// It is a separate package so the audit runs without a display or a Tk interpreter.
package scriptaudit

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// basic types that cannot carry script text when formatted.
var safe_basic_types = map[string]bool{
	"bool": true, "byte": true, "rune": true, "uintptr": true,
	"int": true, "int8": true, "int16": true, "int32": true, "int64": true,
	"uint": true, "uint8": true, "uint16": true, "uint32": true, "uint64": true,
	"float32": true, "float64": true,
}

// reports whether a parameter of type `expr` can carry free text from a caller.
// Every type is free text except numbers, booleans and package types built on them.
func text_type(expr ast.Expr, safe_types map[string]bool) bool {
	switch t := expr.(type) {
	case *ast.Ident:
		return !safe_basic_types[t.Name] && !safe_types[t.Name]
	case *ast.SelectorExpr:
		return !(t.Sel.Name == "Duration")
	case *ast.Ellipsis:
		return text_type(t.Elt, safe_types)
	case *ast.ArrayType:
		return text_type(t.Elt, safe_types)
	}
	return true
}

// reports whether a struct field of type `expr` holds text.
// Narrower than `text_type`: fields that hold widgets, maps or functions are not text.
func field_text_type(expr ast.Expr, string_types map[string]bool) bool {
	switch t := expr.(type) {
	case *ast.Ident:
		return t.Name == "string" || t.Name == "any" || string_types[t.Name]
	case *ast.InterfaceType:
		return true
	case *ast.ArrayType:
		return field_text_type(t.Elt, string_types)
	case *ast.SelectorExpr:
		return t.Sel.Name == "Stringer"
	}
	return false
}

// reports whether `n` is an atk-generated widget, image or font id, which holds no free text.
func generated_id(n ast.Node) bool {
	switch n := n.(type) {
	case *ast.SelectorExpr:
		return n.Sel.Name == "id" || n.Sel.Name == "Id"
	case *ast.CallExpr:
		return generated_id(n.Fun)
	}
	return false
}

// calls whose result is safe to place in a script, or that consume text without returning it.
// A function named `Quote*` or `quote_*` returns script words that are safe by contract; this test audits those functions too.
var sanitisers = map[string]bool{
	"setObjText":          true,
	"setObjTextList":      true,
	"len":                 true,
	"strconv.Itoa":        true,
	"strconv.FormatInt":   true,
	"strconv.FormatFloat": true,
}

func sanitiser(name string) bool {
	short := name[strings.LastIndex(name, ".")+1:]
	return sanitisers[name] || strings.HasPrefix(short, "Quote") || strings.HasPrefix(short, "quote_")
}

// calls whose text is a message for a person, not a script.
var message_calls = map[string]bool{
	"panic":       true,
	"errors.New":  true,
	"fmt.Errorf":  true,
	"fmt.Println": true,
	"log.Println": true,
	"log.Printf":  true,
}

// calls that evaluate their argument as Tcl script: this package's `eval*` wrappers and every `Unsafe*` call.
// The wrappers are sinks by contract, so they are not audited themselves.
var script_sinks = map[string]bool{
	"eval":             true,
	"evalAsString":     true,
	"evalAsInt":        true,
	"evalAsBool":       true,
	"evalAsFloat64":    true,
	"evalAsStringList": true,
	"evalAsIntList":    true,
	"evalAsListObj":    true,
	"evalAsObj":        true,
	"evalAsInt64":      true,
	"evalAsUint":       true,
}

func script_sink(name string) bool {
	short := name[strings.LastIndex(name, ".")+1:]
	return script_sinks[name] || strings.HasPrefix(short, "Unsafe")
}

func call_name(call *ast.CallExpr) string {
	switch f := call.Fun.(type) {
	case *ast.Ident:
		return f.Name
	case *ast.SelectorExpr:
		if x, ok := f.X.(*ast.Ident); ok {
			return x.Name + "." + f.Sel.Name
		}
		return f.Sel.Name
	}
	return ""
}

// reports whether `expr` mentions a tainted identifier outside a sanitiser call.
func tainted(expr ast.Node, taint map[string]bool) bool {
	found := false
	ast.Inspect(expr, func(n ast.Node) bool {
		if found {
			return false
		}
		switch n := n.(type) {
		case *ast.CallExpr:
			if sanitiser(call_name(n)) || generated_id(n) {
				return false
			}
		case *ast.SelectorExpr:
			if generated_id(n) {
				return false
			}
			if taint["."+n.Sel.Name] {
				found = true
			}
		case *ast.Ident:
			if taint[n.Name] {
				found = true
			}
		}
		return true
	})
	return found
}

func func_name(fn *ast.FuncDecl) string {
	if fn.Recv == nil || len(fn.Recv.List) == 0 {
		return fn.Name.Name
	}
	recv := fn.Recv.List[0].Type
	if star, ok := recv.(*ast.StarExpr); ok {
		recv = star.X
	}
	if idx, ok := recv.(*ast.IndexExpr); ok {
		recv = idx.X
	}
	if id, ok := recv.(*ast.Ident); ok {
		return id.Name + "." + fn.Name.Name
	}
	return fn.Name.Name
}

// returns the free-text parameters and fields of `fn` that reach a script without passing through a sanitiser.
// A text field `f` is tracked under the key `.f`.
func audit_func(fn *ast.FuncDecl, safe_types map[string]bool, text_fields map[string]bool) []string {
	taint := map[string]bool{}
	origin := map[string]string{}
	for name := range text_fields {
		taint["."+name] = true
		origin["."+name] = "field " + name
	}
	for _, field := range fn.Type.Params.List {
		if !text_type(field.Type, safe_types) {
			continue
		}
		for _, name := range field.Names {
			taint[name.Name] = true
			origin[name.Name] = name.Name
		}
	}
	if fn.Body == nil {
		return nil
	}

	// propagate through local assignments until nothing changes.
	mark := func(lhs ast.Expr, from ast.Node) bool {
		id, ok := lhs.(*ast.Ident)
		if !ok || id.Name == "_" || taint[id.Name] {
			return false
		}
		taint[id.Name] = true
		ast.Inspect(from, func(n ast.Node) bool {
			key := ""
			switch src := n.(type) {
			case *ast.Ident:
				key = src.Name
			case *ast.SelectorExpr:
				key = "." + src.Sel.Name
			}
			if origin[key] != "" && origin[id.Name] == "" {
				origin[id.Name] = origin[key]
			}
			return true
		})
		return true
	}
	for changed := true; changed; {
		changed = false
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.AssignStmt:
				for i, lhs := range n.Lhs {
					rhs := n.Rhs[0]
					if len(n.Rhs) == len(n.Lhs) {
						rhs = n.Rhs[i]
					}
					if tainted(rhs, taint) && mark(lhs, rhs) {
						changed = true
					}
				}
			case *ast.ValueSpec:
				for i, name := range n.Names {
					if i < len(n.Values) && tainted(n.Values[i], taint) && mark(name, n.Values[i]) {
						changed = true
					}
				}
			case *ast.RangeStmt:
				if tainted(n.X, taint) {
					if n.Key != nil && mark(n.Key, n.X) {
						changed = true
					}
					if n.Value != nil && mark(n.Value, n.X) {
						changed = true
					}
				}
			case *ast.CallExpr:
				// `list = append(list, s)`
				if call_name(n) == "append" && len(n.Args) > 1 {
					for _, arg := range n.Args[1:] {
						if tainted(arg, taint) && mark(n.Args[0], arg) {
							changed = true
						}
					}
				}
			}
			return true
		})
	}

	reached := map[string]bool{}
	report := func(arg ast.Expr) {
		ast.Inspect(arg, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok && sanitiser(call_name(call)) {
				return false
			}
			if generated_id(n) {
				return false
			}
			if id, ok := n.(*ast.Ident); ok && taint[id.Name] {
				reached[origin[id.Name]] = true
			}
			if sel, ok := n.(*ast.SelectorExpr); ok && taint["."+sel.Sel.Name] {
				reached[origin["."+sel.Sel.Name]] = true
			}
			return true
		})
	}
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		name := call_name(call)
		if message_calls[name] {
			return false
		}
		args := []ast.Expr{}
		switch {
		case name == "fmt.Sprintf" && len(call.Args) > 1:
			args = call.Args[1:]
		case script_sink(name) && len(call.Args) > 0:
			args = call.Args[:1]
		}
		for _, arg := range args {
			if tainted(arg, taint) {
				report(arg)
			}
		}
		return true
	})

	params := []string{}
	for p := range reached {
		params = append(params, p)
	}
	sort.Strings(params)
	return params
}

// returns "Func: param, param" for each exported function in this package that places a free-text parameter in a script.
func audit_package(t *testing.T) map[string]string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join("..", "..", "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("no Go files found in package `tk`")
	}
	fset := token.NewFileSet()
	parsed := []*ast.File{}
	for _, path := range files {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		file, err := parser.ParseFile(fset, path, src, 0)
		if err != nil {
			t.Fatal(err)
		}
		parsed = append(parsed, file)
	}

	// package types built on numbers or booleans, and package types built on strings, such as enums.
	safe_types := map[string]bool{}
	string_types := map[string]bool{}
	for _, file := range parsed {
		ast.Inspect(file, func(n ast.Node) bool {
			if spec, ok := n.(*ast.TypeSpec); ok {
				if id, ok := spec.Type.(*ast.Ident); ok && safe_basic_types[id.Name] {
					safe_types[spec.Name.Name] = true
				}
				if id, ok := spec.Type.(*ast.Ident); ok && id.Name == "string" {
					string_types[spec.Name.Name] = true
				}
			}
			return true
		})
	}

	// struct fields that hold text. `id` holds an atk-generated id.
	text_fields := map[string]bool{}
	for _, file := range parsed {
		ast.Inspect(file, func(n ast.Node) bool {
			if st, ok := n.(*ast.StructType); ok {
				for _, field := range st.Fields.List {
					if !field_text_type(field.Type, string_types) {
						continue
					}
					for _, name := range field.Names {
						if name.Name != "id" {
							text_fields[name.Name] = true
						}
					}
				}
			}
			return true
		})
	}

	findings := map[string]string{}
	for _, file := range parsed {
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok {
				continue
			}
			if fn.Recv == nil && script_sinks[fn.Name.Name] {
				continue
			}
			if fn.Recv != nil && (fn.Name.Name == "String" || fn.Name.Name == "Error") {
				// formats text for a person, not a script.
				continue
			}
			if params := audit_func(fn, safe_types, text_fields); len(params) > 0 {
				findings[func_name(fn)] = strings.Join(params, ", ")
			}
		}
	}
	return findings
}

// exported functions allowed to place a free-text parameter in a script, each with the reason.
// The full list, with the outcome for each function, is in `SECURITY.md`.
var audit_allowed = map[string]string{
	"baseNamedId.GetId": "builds an id from an atk prefix constant and a counter; the result is not a script",
	"safeNamedId.GetId": "builds an id from an atk prefix constant and a counter; the result is not a script",
	"dumpWidgetHelp":    "builds a debug listing of the widget tree; the result is not a script",
}

// fails when a function places free text in a script and is not named `Unsafe*` or listed in `audit_allowed`.
func TestScriptAudit(t *testing.T) {
	actual := audit_package(t)
	names := []string{}
	for name := range actual {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		short := name[strings.LastIndex(name, ".")+1:]
		if strings.HasPrefix(short, "Unsafe") {
			continue
		}
		if _, ok := audit_allowed[name]; ok {
			continue
		}
		t.Errorf("%s places free text in a script: %s", name, actual[name])
	}
	for name := range audit_allowed {
		if _, ok := actual[name]; !ok {
			t.Errorf("%s is in audit_allowed but no longer places free text in a script", name)
		}
	}
}
