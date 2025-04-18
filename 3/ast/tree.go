package ast

import "fmt"

// Tree is the display form of a MiniSoft AST. Labels retain the operation and
// operand order even when two node types have the same fields.
type Tree struct {
	Label    string `json:"label"`
	Children []Tree `json:"children,omitempty"`
}

func branch(label string, kids ...Tree) Tree { return Tree{label, kids} }
func body(label string, statements []Statement) Tree {
	t := branch(label)
	for _, s := range statements {
		t.Children = append(t.Children, tree(s))
	}
	return t
}
func (p *Program) Tree() Tree {
	decls := branch("Declarations")
	for _, d := range p.Declarations {
		label := d.Name + " : " + d.Type
		if d.Size > 0 {
			label = fmt.Sprintf("%s : [%s; %d]", d.Name, d.Type, d.Size)
		}
		n := branch(label)
		if d.Constant != nil {
			n = branch("Const "+label, tree(d.Constant))
		}
		if d.Function != nil {
			n.Label = "Function " + label
			for _, b := range d.Function.Parameters {
				n.Children = append(n.Children, branch(b.Name+" : "+b.Type))
			}
			n.Children = append(n.Children, branch("Return", tree(d.Function.Result)))
		}
		decls.Children = append(decls.Children, n)
	}
	return branch(p.Name, decls, body("Body", p.Statements))
}
func reference(name string, index Expression) Tree {
	if index != nil {
		return branch(name, branch("Index", tree(index)))
	}
	return branch(name)
}
func tree(node Node) Tree {
	switch n := node.(type) {
	case *IdentifierExpression:
		return reference(n.Name, n.Index)
	case *IntegerLiteral:
		return branch(fmt.Sprint(n.Value))
	case *FloatLiteral:
		return branch(fmt.Sprint(n.Value))
	case *BinaryExpression:
		return branch(n.Operator, tree(n.Left), tree(n.Right))
	case *UnaryExpression:
		return branch(n.Operator, tree(n.Operand))
	case *AssignmentStatement:
		return branch(":=", reference(n.Target, n.Index), tree(n.Value))
	case *InputStatement:
		return branch("Input", reference(n.Target, n.Index))
	case *OutputStatement:
		t := branch("Output")
		if n.Message != "" {
			t.Children = append(t.Children, branch(n.Message))
		}
		for _, e := range n.Values {
			t.Children = append(t.Children, tree(e))
		}
		return t
	case *Call:
		t := branch("Call " + n.Name)
		for _, e := range n.Arguments {
			t.Children = append(t.Children, tree(e))
		}
		return t
	case *IfStatement:
		t := branch("If", tree(n.Condition), body("Then", n.ThenBody))
		if n.ElseBody != nil {
			t.Children = append(t.Children, body("Else", n.ElseBody))
		}
		return t
	case *WhileStatement:
		return branch("Do", body("Body", n.Body), branch("While", tree(n.Condition)))
	case *ForStatement:
		t := branch("For "+n.Variable, branch("From", tree(n.From)), branch("To", tree(n.To)))
		if n.Step != nil {
			t.Children = append(t.Children, branch("Step", tree(n.Step)))
		}
		t.Children = append(t.Children, body("Body", n.Body))
		return t
	}
	return branch(node.TokenLiteral())
}
