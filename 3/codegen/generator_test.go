package codegen

import (
	"minisoft-compiler/parser"
	"strings"
	"testing"
)

func TestSemanticErrors(t *testing.T) {
	for _, c := range []struct{ decl, body, want string }{
		{"let x: Int;", "x := 1.5;", "expected Int"},
		{"", "missing := 0;", "undefined variable"},
		{"@define Const x: Int = 1;", "input(x);", "constant"},
		{"let x: [Int; 4];", "output(x[4]);", "bounds"},
		{"let x: [Int; 4];", "output(x);", "array index"},
		{"let f = fn(x: Int): Int {return x;};", "output(f());", "expects 1"},
		{"let f = fn(): Int {return 2.5;};", "", "expected Int"},
		{"let x,x: Int;", "", "duplicate declaration"},
	} {
		p, err := parser.NewParser().Parse("MainPrgrm p; Var " + c.decl + " BeginPg " + c.body + " EndPg;")
		if err != nil {
			t.Fatal(err)
		}
		_, err = Compile(p)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v", c.want, err)
		}
	}
}

func TestDivisionOperandTypes(t *testing.T) {
	for _, test := range []struct {
		expression string
		checked    bool
	}{
		{"8 / divisor", true}, {"8.0 / divisor", false}, {"8 / 2.0", false},
	} {
		program, err := parser.NewParser().Parse("MainPrgrm p; Var let divisor: Int; BeginPg output(" + test.expression + "); EndPg;")
		if err != nil {
			t.Fatal(err)
		}
		code, err := Compile(program)
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Contains(code, "/ checked_divisor("); got != test.checked {
			t.Errorf("%s: checked = %t, want %t", test.expression, got, test.checked)
		}
	}
}
