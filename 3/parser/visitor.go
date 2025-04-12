package parser

import (
	"fmt"
	"github.com/antlr4-go/antlr/v4"
	"minisoft-compiler/ast"
	"strconv"
	"strings"
)

type ASTVisitor struct {
	positions map[ast.Node]ast.Position
	err       error
}

func NewASTVisitor() *ASTVisitor { return &ASTVisitor{positions: make(map[ast.Node]ast.Position)} }
func (v *ASTVisitor) mark(n ast.Node, c antlr.ParserRuleContext) {
	t := c.GetStart()
	v.positions[n] = ast.Position{Line: t.GetLine(), Column: t.GetColumn() + 1}
}
func (v *ASTVisitor) number(raw string, c antlr.ParserRuleContext) ast.Expression {
	s := strings.Join(strings.Fields(strings.Trim(raw, "()")), "")
	if strings.Contains(s, ".") {
		f, e := strconv.ParseFloat(s, 64)
		if e == nil {
			return &ast.FloatLiteral{Value: f}
		}
	} else {
		i, e := strconv.ParseInt(s, 10, 16)
		if e == nil {
			return &ast.IntegerLiteral{Value: i}
		}
	}
	v.err = fmt.Errorf("%d:%d: numeric literal out of range: %s", c.GetStart().GetLine(), c.GetStart().GetColumn()+1, raw)
	return &ast.IntegerLiteral{}
}
func (v *ASTVisitor) expr(c antlr.ParserRuleContext) ast.Expression {
	var e ast.Expression
	if p, ok := c.(*PrimaryContext); ok {
		switch {
		case p.Call() != nil:
			call := p.Call()
			n := &ast.Call{Name: call.ID().GetText()}
			for _, arg := range call.AllExpression() {
				n.Arguments = append(n.Arguments, v.expr(arg))
			}
			e = n
		case p.ID() != nil:
			n := &ast.IdentifierExpression{Name: p.ID().GetText()}
			if p.Expression() != nil {
				n.Index = v.expr(p.Expression())
			}
			e = n
		case p.NOT() != nil:
			e = &ast.UnaryExpression{Operator: "!", Operand: v.expr(p.Expression())}
		case p.Expression() != nil:
			return v.expr(p.Expression())
		default:
			e = v.number(p.GetText(), c)
		}
	} else {
		e = v.expr(c.GetChild(0).(antlr.ParserRuleContext))
		for i := 1; i < c.GetChildCount(); i += 2 {
			e = &ast.BinaryExpression{Left: e, Operator: c.GetChild(i).(antlr.TerminalNode).GetText(), Right: v.expr(c.GetChild(i + 1).(antlr.ParserRuleContext))}
			v.mark(e, c)
		}
		return e
	}
	v.mark(e, c)
	return e
}
func (v *ASTVisitor) program(c IProgramContext) *ast.Program {
	p := &ast.Program{Name: c.ID().GetText(), Positions: v.positions}
	for _, decl := range c.AllDeclaration() {
		d := decl.DeclarationList()
		for _, id := range d.AllID() {
			t := id.GetSymbol()
			n := ast.Declaration{Binding: ast.Binding{Name: id.GetText(), Type: d.Type_().GetText()}, Position: ast.Position{Line: t.GetLine(), Column: t.GetColumn() + 1}}
			if d.ENTIER() != nil {
				size, err := strconv.ParseUint(d.ENTIER().GetText(), 10, 15)
				if err != nil || size == 0 {
					v.err = fmt.Errorf("%d:%d: invalid array size", n.Line, n.Column)
				}
				n.Size = int(size)
			}
			if d.Constant() != nil {
				n.Constant = v.number(d.Constant().GetText(), d.Constant())
			}
			if d.FN() != nil {
				f := &ast.Function{Result: v.expr(d.Expression())}
				if params := d.Parameters(); params != nil {
					for i, id := range params.AllID() {
						f.Parameters = append(f.Parameters, ast.Binding{Name: id.GetText(), Type: params.Type_(i).GetText()})
					}
				}
				n.Function = f
			}
			p.Declarations = append(p.Declarations, n)
		}
	}
	p.Statements = v.body(c.Instructions())
	return p
}
func (v *ASTVisitor) body(c IInstructionsContext) []ast.Statement {
	var result []ast.Statement
	for _, i := range c.AllInstruction() {
		var s ast.Statement
		switch {
		case i.Affectation() != nil:
			a := i.Affectation()
			xs := a.AllExpression()
			n := &ast.AssignmentStatement{Target: a.ID().GetText(), Value: v.expr(xs[len(xs)-1])}
			if len(xs) == 2 {
				n.Index = v.expr(xs[0])
			}
			s = n
		case i.Condition() != nil:
			a := i.Condition()
			n := &ast.IfStatement{Condition: v.expr(a.Expression()), ThenBody: v.body(a.Block(0).Instructions())}
			if a.ELSE() != nil {
				n.ElseBody = v.body(a.Block(1).Instructions())
			}
			s = n
		case i.BoucleDo() != nil:
			a := i.BoucleDo()
			s = &ast.WhileStatement{Condition: v.expr(a.Expression()), Body: v.body(a.Block().Instructions())}
		case i.BoucleFor() != nil:
			a := i.BoucleFor()
			n := &ast.ForStatement{Variable: a.ID().GetText(), From: v.expr(a.Expression(0)), To: v.expr(a.Expression(1)), Body: v.body(a.Block().Instructions())}
			if a.STEP() != nil {
				n.Step = v.expr(a.Expression(2))
			}
			s = n
		case i.Lecture() != nil:
			a := i.Lecture()
			n := &ast.InputStatement{Target: a.ID().GetText()}
			if a.Expression() != nil {
				n.Index = v.expr(a.Expression())
			}
			s = n
		case i.Ecriture() != nil:
			a := i.Ecriture()
			n := &ast.OutputStatement{}
			if a.STRING() != nil {
				n.Message = a.STRING().GetText()
			}
			for _, e := range a.AllExpression() {
				n.Values = append(n.Values, v.expr(e))
			}
			s = n
		}
		v.mark(s, i)
		result = append(result, s)
	}
	return result
}
