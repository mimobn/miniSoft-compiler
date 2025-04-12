// Code generated from grammar/MinisoftParser.g4 by ANTLR 4.13.2. DO NOT EDIT.

package parser // MinisoftParser

import "github.com/antlr4-go/antlr/v4"

// A complete Visitor for a parse tree produced by MinisoftParser.
type MinisoftParserVisitor interface {
	antlr.ParseTreeVisitor

	// Visit a parse tree produced by MinisoftParser#program.
	VisitProgram(ctx *ProgramContext) interface{}

	// Visit a parse tree produced by MinisoftParser#block.
	VisitBlock(ctx *BlockContext) interface{}

	// Visit a parse tree produced by MinisoftParser#declaration.
	VisitDeclaration(ctx *DeclarationContext) interface{}

	// Visit a parse tree produced by MinisoftParser#declarationList.
	VisitDeclarationList(ctx *DeclarationListContext) interface{}

	// Visit a parse tree produced by MinisoftParser#parameters.
	VisitParameters(ctx *ParametersContext) interface{}

	// Visit a parse tree produced by MinisoftParser#type.
	VisitType(ctx *TypeContext) interface{}

	// Visit a parse tree produced by MinisoftParser#constant.
	VisitConstant(ctx *ConstantContext) interface{}

	// Visit a parse tree produced by MinisoftParser#instructions.
	VisitInstructions(ctx *InstructionsContext) interface{}

	// Visit a parse tree produced by MinisoftParser#instruction.
	VisitInstruction(ctx *InstructionContext) interface{}

	// Visit a parse tree produced by MinisoftParser#affectation.
	VisitAffectation(ctx *AffectationContext) interface{}

	// Visit a parse tree produced by MinisoftParser#expression.
	VisitExpression(ctx *ExpressionContext) interface{}

	// Visit a parse tree produced by MinisoftParser#logicalOr.
	VisitLogicalOr(ctx *LogicalOrContext) interface{}

	// Visit a parse tree produced by MinisoftParser#logicalAnd.
	VisitLogicalAnd(ctx *LogicalAndContext) interface{}

	// Visit a parse tree produced by MinisoftParser#equality.
	VisitEquality(ctx *EqualityContext) interface{}

	// Visit a parse tree produced by MinisoftParser#comparison.
	VisitComparison(ctx *ComparisonContext) interface{}

	// Visit a parse tree produced by MinisoftParser#terme.
	VisitTerme(ctx *TermeContext) interface{}

	// Visit a parse tree produced by MinisoftParser#facteur.
	VisitFacteur(ctx *FacteurContext) interface{}

	// Visit a parse tree produced by MinisoftParser#primary.
	VisitPrimary(ctx *PrimaryContext) interface{}

	// Visit a parse tree produced by MinisoftParser#call.
	VisitCall(ctx *CallContext) interface{}

	// Visit a parse tree produced by MinisoftParser#condition.
	VisitCondition(ctx *ConditionContext) interface{}

	// Visit a parse tree produced by MinisoftParser#boucleDo.
	VisitBoucleDo(ctx *BoucleDoContext) interface{}

	// Visit a parse tree produced by MinisoftParser#boucleFor.
	VisitBoucleFor(ctx *BoucleForContext) interface{}

	// Visit a parse tree produced by MinisoftParser#lecture.
	VisitLecture(ctx *LectureContext) interface{}

	// Visit a parse tree produced by MinisoftParser#ecriture.
	VisitEcriture(ctx *EcritureContext) interface{}
}
