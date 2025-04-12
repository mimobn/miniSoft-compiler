package parser

import (
	"minisoft-compiler/ast"
	"testing"
)

func TestPrecedenceAndComments(t *testing.T) {
	p, err := NewParser().Parse("MainPrgrm p; Var let x,y,z: Int; BeginPg <! - typo -!> EndPg;")
	if err == nil {
		t.Fatal("accepted malformed comment")
	}
	p, err = NewParser().Parse("MainPrgrm p; Var let x,y,z: Int; BeginPg <!- a-b -!> x := 1+2*3; EndPg;")
	if err != nil {
		t.Fatal(err)
	}
	e := p.Statements[0].(*ast.AssignmentStatement).Value.(*ast.BinaryExpression)
	if len(p.Declarations) != 3 || e.Operator != "+" || e.Right.(*ast.BinaryExpression).Operator != "*" {
		t.Fatal(p)
	}
}
func TestFullInput(t *testing.T) {
	for _, s := range []string{"MainPrgrm p; Var BeginPg EndPg; garbage", "MainPrgrm p; Var BeginPg @ EndPg;", "MainPrgrm p; Var BeginPg output(32768); EndPg;"} {
		if _, err := NewParser().Parse(s); err == nil {
			t.Error(s)
		}
	}
}
