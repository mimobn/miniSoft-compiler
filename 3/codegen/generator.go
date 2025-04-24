// Package codegen checks MiniSoft types and emits a self-contained C99 program.
package codegen

import (
	"fmt"
	"maps"
	"minisoft-compiler/ast"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type Generator struct{ outputFile *os.File }

func NewGenerator(path string) (*Generator, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return nil, err
	}
	f, err := os.Create(path)
	if err != nil {
		return nil, err
	}
	return &Generator{f}, nil
}
func (g *Generator) Close() error { return g.outputFile.Close() }
func (g *Generator) Generate(p *ast.Program) error {
	s, err := Compile(p)
	if err != nil {
		return err
	}
	_, err = g.outputFile.WriteString(s)
	return err
}

type value struct{ code, typ string }
type emitter struct {
	strings.Builder
	symbols map[string]ast.Declaration
	program *ast.Program
	err     error
	depth   int
}

func (g *emitter) line(format string, args ...any) {
	g.WriteString(strings.Repeat("    ", g.depth))
	fmt.Fprintf(&g.Builder, format, args...)
	g.WriteByte('\n')
}
func (g *emitter) fail(pos ast.Position, format string, args ...any) {
	if g.err == nil {
		g.err = fmt.Errorf("%d:%d: %s", pos.Line, pos.Column, fmt.Sprintf(format, args...))
	}
}
func ctype(t string) string {
	if t == "Float" {
		return "double"
	}
	return "int"
}
func (g *emitter) compatible(pos ast.Position, t string, v value) {
	if t == "Int" && v.typ == "Float" {
		g.fail(pos, "expected Int, got Float")
	}
}
func signature(d ast.Declaration) string {
	var args []string
	for _, p := range d.Function.Parameters {
		args = append(args, ctype(p.Type)+" ms_"+p.Name)
	}
	if len(args) == 0 {
		args = []string{"void"}
	}
	return ctype(d.Type) + " ms_" + d.Name + "(" + strings.Join(args, ", ") + ")"
}
func Compile(p *ast.Program) (string, error) {
	g := &emitter{program: p, symbols: make(map[string]ast.Declaration)}
	g.line("#include <stdio.h>\n#include <stdlib.h>")
	g.line("static int checked_index(int i,int n){ if(i<0 || i>=n){ fputs(\"array index out of bounds\\n\", stderr); exit(1); } return i; }")
	g.line("static int checked_divisor(int divisor, int line, int column) {")
	g.line("    if (divisor == 0) {")
	g.line("        fprintf(stderr, \"%%d:%%d: integer division by zero\\n\", line, column);")
	g.line("        exit(EXIT_FAILURE);")
	g.line("    }")
	g.line("    return divisor;")
	g.line("}")

	for _, d := range p.Declarations {
		if _, ok := g.symbols[d.Name]; ok {
			g.fail(d.Position, "duplicate declaration of %s", d.Name)
		}
		g.symbols[d.Name] = d
		switch {
		case d.Function != nil:
			g.line("static %s;", signature(d))
		case d.Constant != nil:
			v := g.expr(d.Constant)
			g.compatible(d.Position, d.Type, v)
			g.line("static const %s ms_%s = %s;", ctype(d.Type), d.Name, v.code)
		case d.Size > 0:
			g.line("static %s ms_%s[%d];", ctype(d.Type), d.Name, d.Size)
		default:
			g.line("static %s ms_%s;", ctype(d.Type), d.Name)
		}
	}
	for _, d := range p.Declarations {
		if d.Function == nil {
			continue
		}
		outer := g.symbols
		g.symbols = maps.Clone(outer)
		seen := map[string]bool{}
		for _, b := range d.Function.Parameters {
			if seen[b.Name] {
				g.fail(d.Position, "duplicate parameter %s", b.Name)
			}
			seen[b.Name] = true
			g.symbols[b.Name] = ast.Declaration{Binding: b}
		}
		v := g.expr(d.Function.Result)
		g.compatible(d.Position, d.Type, v)
		g.line("static %s { return %s; }", signature(d), v.code)
		g.symbols = outer
	}
	g.line("int main(void) {")
	g.depth++
	g.body(p.Statements)
	g.line("return 0;")
	g.depth--
	g.line("}")
	if g.err != nil {
		return "", g.err
	}
	return g.String(), nil
}
func (g *emitter) ref(pos ast.Position, name string, index ast.Expression, write bool) value {
	d, ok := g.symbols[name]
	if !ok {
		g.fail(pos, "undefined variable %s", name)
	}
	if d.Function != nil {
		g.fail(pos, "%s requires a function call", name)
	}
	if write && d.Constant != nil {
		g.fail(pos, "cannot modify constant %s", name)
	}
	s := "ms_" + name
	if (index != nil) != (d.Size > 0) {
		g.fail(pos, "incorrect use of array index for %s", name)
	}
	if index != nil {
		v := g.expr(index)
		g.compatible(pos, "Int", v)
		if n, ok := index.(*ast.IntegerLiteral); ok && (n.Value < 0 || n.Value >= int64(d.Size)) {
			g.fail(pos, "array index out of bounds for %s", name)
		}
		s += fmt.Sprintf("[checked_index(%s,%d)]", v.code, d.Size)
	}
	return value{s, d.Type}
}
func (g *emitter) expr(e ast.Expression) value {
	pos := g.program.Positions[e]
	switch n := e.(type) {
	case *ast.IntegerLiteral:
		return value{strconv.FormatInt(n.Value, 10), "Int"}
	case *ast.FloatLiteral:
		return value{strconv.FormatFloat(n.Value, 'e', -1, 64), "Float"}
	case *ast.IdentifierExpression:
		return g.ref(pos, n.Name, n.Index, false)
	case *ast.Call:
		d, ok := g.symbols[n.Name]
		if !ok || d.Function == nil {
			g.fail(pos, "undefined function %s", n.Name)
			return value{}
		}
		if len(n.Arguments) != len(d.Function.Parameters) {
			g.fail(pos, "function %s expects %d arguments", n.Name, len(d.Function.Parameters))
			return value{}
		}
		var args []string
		for i, e := range n.Arguments {
			v := g.expr(e)
			g.compatible(pos, d.Function.Parameters[i].Type, v)
			args = append(args, v.code)
		}
		return value{"ms_" + n.Name + "(" + strings.Join(args, ", ") + ")", d.Type}
	case *ast.UnaryExpression:
		return value{"(!" + g.expr(n.Operand).code + ")", "Int"}
	case *ast.BinaryExpression:
		a, b := g.expr(n.Left), g.expr(n.Right)
		op := n.Operator
		t := "Int"
		switch op {
		case "AND":
			op = "&&"
		case "OR":
			op = "||"
		case "+", "-", "*", "/":
			if a.typ == "Float" || b.typ == "Float" {
				t = "Float"
			}
		}
		if op == "/" && t == "Int" {
			b.code = fmt.Sprintf("checked_divisor(%s, %d, %d)", b.code, pos.Line, pos.Column)
		}
		return value{"(" + a.code + " " + op + " " + b.code + ")", t}
	}
	g.fail(pos, "unsupported expression %T", e)
	return value{}
}
func (g *emitter) block(stmts []ast.Statement) { g.depth++; g.body(stmts); g.depth-- }
func (g *emitter) body(stmts []ast.Statement) {
	for _, s := range stmts {
		pos := g.program.Positions[s]
		switch n := s.(type) {
		case *ast.AssignmentStatement:
			a := g.ref(pos, n.Target, n.Index, true)
			v := g.expr(n.Value)
			g.compatible(pos, a.typ, v)
			g.line("%s = %s;", a.code, v.code)
		case *ast.InputStatement:
			v := g.ref(pos, n.Target, n.Index, true)
			format := "%d"
			if v.typ == "Float" {
				format = "%lf"
			}
			g.line("if (scanf(\"%s\", &%s) != 1) { fputs(\"invalid input\\n\", stderr); return 1; }", format, v.code)
		case *ast.OutputStatement:
			if n.Message != "" {
				literal, err := cString(n.Message)
				if err != nil {
					g.fail(pos, "%s", err)
					continue
				}
				g.line("fwrite(%[1]s, 1, sizeof(%[1]s)-1, stdout);", literal)
			}
			for _, e := range n.Values {
				v := g.expr(e)
				format := "%d"
				if v.typ == "Float" {
					format = "%g"
				}
				g.line("printf(\"%s\", %s);", format, v.code)
			}
			g.line("putchar('\\n');")
		case *ast.IfStatement:
			g.line("if (%s) {", g.expr(n.Condition).code)
			g.block(n.ThenBody)
			if n.ElseBody != nil {
				g.line("} else {")
				g.block(n.ElseBody)
			}
			g.line("}")
		case *ast.WhileStatement:
			g.line("do {")
			g.block(n.Body)
			g.line("} while (%s);", g.expr(n.Condition).code)
		case *ast.ForStatement:
			start, end := g.expr(n.From), g.expr(n.To)
			step := value{"1", "Int"}
			if n.Step != nil {
				step = g.expr(n.Step)
			}
			for _, v := range []value{start, end, step} {
				g.compatible(pos, "Int", v)
			}
			g.line("{")
			g.depth++
			g.line("int first = %s, last = %s, step = %s;", start.code, end.code, step.code)
			g.line("if (!step) { fputs(\"zero loop step\\n\", stderr); return 1; }")
			g.line("for (int ms_%[1]s = first; step > 0 ? ms_%[1]s <= last : ms_%[1]s >= last; ms_%[1]s += step) {", n.Variable)
			outer := g.symbols
			g.symbols = maps.Clone(outer)
			g.symbols[n.Variable] = ast.Declaration{Binding: ast.Binding{Name: n.Variable, Type: "Int"}}
			g.block(n.Body)
			g.symbols = outer
			g.line("}")
			g.depth--
			g.line("}")
		default:
			g.fail(pos, "unsupported statement %T", s)
		}
	}
}
