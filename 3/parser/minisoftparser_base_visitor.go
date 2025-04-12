// Code generated from grammar/MinisoftParser.g4 by ANTLR 4.13.2. DO NOT EDIT.

package parser // MinisoftParser

import "github.com/antlr4-go/antlr/v4"

type BaseMinisoftParserVisitor struct {
	*antlr.BaseParseTreeVisitor
}

func (v *BaseMinisoftParserVisitor) VisitProgram(ctx *ProgramContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseMinisoftParserVisitor) VisitBlock(ctx *BlockContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseMinisoftParserVisitor) VisitDeclaration(ctx *DeclarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseMinisoftParserVisitor) VisitDeclarationList(ctx *DeclarationListContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseMinisoftParserVisitor) VisitParameters(ctx *ParametersContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseMinisoftParserVisitor) VisitType(ctx *TypeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseMinisoftParserVisitor) VisitConstant(ctx *ConstantContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseMinisoftParserVisitor) VisitInstructions(ctx *InstructionsContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseMinisoftParserVisitor) VisitInstruction(ctx *InstructionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseMinisoftParserVisitor) VisitAffectation(ctx *AffectationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseMinisoftParserVisitor) VisitExpression(ctx *ExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseMinisoftParserVisitor) VisitLogicalOr(ctx *LogicalOrContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseMinisoftParserVisitor) VisitLogicalAnd(ctx *LogicalAndContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseMinisoftParserVisitor) VisitEquality(ctx *EqualityContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseMinisoftParserVisitor) VisitComparison(ctx *ComparisonContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseMinisoftParserVisitor) VisitTerme(ctx *TermeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseMinisoftParserVisitor) VisitFacteur(ctx *FacteurContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseMinisoftParserVisitor) VisitPrimary(ctx *PrimaryContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseMinisoftParserVisitor) VisitCall(ctx *CallContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseMinisoftParserVisitor) VisitCondition(ctx *ConditionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseMinisoftParserVisitor) VisitBoucleDo(ctx *BoucleDoContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseMinisoftParserVisitor) VisitBoucleFor(ctx *BoucleForContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseMinisoftParserVisitor) VisitLecture(ctx *LectureContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseMinisoftParserVisitor) VisitEcriture(ctx *EcritureContext) interface{} {
	return v.VisitChildren(ctx)
}
