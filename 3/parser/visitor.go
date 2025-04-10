package parser

import (
	"minisoft-compiler/ast"
)

// ASTVisitor visits the parse tree and builds an AST
type ASTVisitor struct {
	*BaseMinisoftParserVisitor
}

// NewASTVisitor creates a new ASTVisitor
func NewASTVisitor() *ASTVisitor {
	return &ASTVisitor{
		BaseMinisoftParserVisitor: &BaseMinisoftParserVisitor{},
	}
}

// Visit implements the ast.Visitor interface
func (v *ASTVisitor) Visit(node interface{}) interface{} {
	switch n := node.(type) {
	case *ProgramContext:
		return v.VisitProgram(n)
	case *InstructionContext:
		return v.VisitInstruction(n)
	case *DeclarationContext:
		return v.VisitDeclaration(n)
	case *AffectationContext:
		return v.VisitAffectation(n)
	case *ExpressionContext:
		return v.VisitExpression(n)
	case *ConditionContext:
		return v.VisitCondition(n)
	case *BoucleDoContext:
		return v.VisitBoucleDo(n)
	case *BoucleForContext:
		return v.VisitBoucleFor(n)
	case *LectureContext:
		return v.VisitLecture(n)
	case *EcritureContext:
		return v.VisitEcriture(n)
	default:
		return nil
	}
}

// VisitProgram visits the program node
func (v *ASTVisitor) VisitProgram(ctx *ProgramContext) interface{} {
	program := &ast.Program{
		Statements: make([]ast.Statement, 0),
	}

	// Visit the instructions
	if instructions := ctx.Instructions(); instructions != nil {
		for _, instruction := range instructions.AllInstruction() {
			if stmtResult := v.Visit(instruction); stmtResult != nil {
				if stmt, ok := stmtResult.(ast.Statement); ok {
					program.Statements = append(program.Statements, stmt)
				}
			}
		}
	}

	return program
}

// VisitInstruction visits an instruction node
func (v *ASTVisitor) VisitInstruction(ctx *InstructionContext) interface{} {
	if ctx.Affectation() != nil {
		return v.Visit(ctx.Affectation())
	} else if ctx.Condition() != nil {
		return v.Visit(ctx.Condition())
	} else if ctx.BoucleDo() != nil {
		return v.Visit(ctx.BoucleDo())
	} else if ctx.BoucleFor() != nil {
		return v.Visit(ctx.BoucleFor())
	} else if ctx.Lecture() != nil {
		return v.Visit(ctx.Lecture())
	} else if ctx.Ecriture() != nil {
		return v.Visit(ctx.Ecriture())
	}
	return nil
}

// VisitDeclaration visits a declaration node
func (v *ASTVisitor) VisitDeclaration(ctx *DeclarationContext) interface{} {
	// TODO: Implement declaration visitor
	return nil
}

// VisitAffectation visits an assignment node
func (v *ASTVisitor) VisitAffectation(ctx *AffectationContext) interface{} {
	// TODO: Implement assignment visitor
	return nil
}

// VisitExpression visits an expression node
func (v *ASTVisitor) VisitExpression(ctx *ExpressionContext) interface{} {
	// TODO: Implement expression visitor
	return nil
}

// VisitCondition visits an if statement node
func (v *ASTVisitor) VisitCondition(ctx *ConditionContext) interface{} {
	// TODO: Implement if statement visitor
	return nil
}

// VisitBoucleDo visits a while statement node
func (v *ASTVisitor) VisitBoucleDo(ctx *BoucleDoContext) interface{} {
	// TODO: Implement while statement visitor
	return nil
}

// VisitBoucleFor visits a for statement node
func (v *ASTVisitor) VisitBoucleFor(ctx *BoucleForContext) interface{} {
	// TODO: Implement for statement visitor
	return nil
}

// VisitLecture visits an input statement node
func (v *ASTVisitor) VisitLecture(ctx *LectureContext) interface{} {
	// TODO: Implement input statement visitor
	return nil
}

// VisitEcriture visits an output statement node
func (v *ASTVisitor) VisitEcriture(ctx *EcritureContext) interface{} {
	// TODO: Implement output statement visitor
	return nil
}
