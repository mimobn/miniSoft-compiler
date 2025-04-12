// Code generated from grammar/MinisoftParser.g4 by ANTLR 4.13.2. DO NOT EDIT.

package parser // MinisoftParser

import "github.com/antlr4-go/antlr/v4"

// MinisoftParserListener is a complete listener for a parse tree produced by MinisoftParser.
type MinisoftParserListener interface {
	antlr.ParseTreeListener

	// EnterProgram is called when entering the program production.
	EnterProgram(c *ProgramContext)

	// EnterBlock is called when entering the block production.
	EnterBlock(c *BlockContext)

	// EnterDeclaration is called when entering the declaration production.
	EnterDeclaration(c *DeclarationContext)

	// EnterDeclarationList is called when entering the declarationList production.
	EnterDeclarationList(c *DeclarationListContext)

	// EnterParameters is called when entering the parameters production.
	EnterParameters(c *ParametersContext)

	// EnterType is called when entering the type production.
	EnterType(c *TypeContext)

	// EnterConstant is called when entering the constant production.
	EnterConstant(c *ConstantContext)

	// EnterInstructions is called when entering the instructions production.
	EnterInstructions(c *InstructionsContext)

	// EnterInstruction is called when entering the instruction production.
	EnterInstruction(c *InstructionContext)

	// EnterAffectation is called when entering the affectation production.
	EnterAffectation(c *AffectationContext)

	// EnterExpression is called when entering the expression production.
	EnterExpression(c *ExpressionContext)

	// EnterLogicalOr is called when entering the logicalOr production.
	EnterLogicalOr(c *LogicalOrContext)

	// EnterLogicalAnd is called when entering the logicalAnd production.
	EnterLogicalAnd(c *LogicalAndContext)

	// EnterEquality is called when entering the equality production.
	EnterEquality(c *EqualityContext)

	// EnterComparison is called when entering the comparison production.
	EnterComparison(c *ComparisonContext)

	// EnterTerme is called when entering the terme production.
	EnterTerme(c *TermeContext)

	// EnterFacteur is called when entering the facteur production.
	EnterFacteur(c *FacteurContext)

	// EnterPrimary is called when entering the primary production.
	EnterPrimary(c *PrimaryContext)

	// EnterCall is called when entering the call production.
	EnterCall(c *CallContext)

	// EnterCondition is called when entering the condition production.
	EnterCondition(c *ConditionContext)

	// EnterBoucleDo is called when entering the boucleDo production.
	EnterBoucleDo(c *BoucleDoContext)

	// EnterBoucleFor is called when entering the boucleFor production.
	EnterBoucleFor(c *BoucleForContext)

	// EnterLecture is called when entering the lecture production.
	EnterLecture(c *LectureContext)

	// EnterEcriture is called when entering the ecriture production.
	EnterEcriture(c *EcritureContext)

	// ExitProgram is called when exiting the program production.
	ExitProgram(c *ProgramContext)

	// ExitBlock is called when exiting the block production.
	ExitBlock(c *BlockContext)

	// ExitDeclaration is called when exiting the declaration production.
	ExitDeclaration(c *DeclarationContext)

	// ExitDeclarationList is called when exiting the declarationList production.
	ExitDeclarationList(c *DeclarationListContext)

	// ExitParameters is called when exiting the parameters production.
	ExitParameters(c *ParametersContext)

	// ExitType is called when exiting the type production.
	ExitType(c *TypeContext)

	// ExitConstant is called when exiting the constant production.
	ExitConstant(c *ConstantContext)

	// ExitInstructions is called when exiting the instructions production.
	ExitInstructions(c *InstructionsContext)

	// ExitInstruction is called when exiting the instruction production.
	ExitInstruction(c *InstructionContext)

	// ExitAffectation is called when exiting the affectation production.
	ExitAffectation(c *AffectationContext)

	// ExitExpression is called when exiting the expression production.
	ExitExpression(c *ExpressionContext)

	// ExitLogicalOr is called when exiting the logicalOr production.
	ExitLogicalOr(c *LogicalOrContext)

	// ExitLogicalAnd is called when exiting the logicalAnd production.
	ExitLogicalAnd(c *LogicalAndContext)

	// ExitEquality is called when exiting the equality production.
	ExitEquality(c *EqualityContext)

	// ExitComparison is called when exiting the comparison production.
	ExitComparison(c *ComparisonContext)

	// ExitTerme is called when exiting the terme production.
	ExitTerme(c *TermeContext)

	// ExitFacteur is called when exiting the facteur production.
	ExitFacteur(c *FacteurContext)

	// ExitPrimary is called when exiting the primary production.
	ExitPrimary(c *PrimaryContext)

	// ExitCall is called when exiting the call production.
	ExitCall(c *CallContext)

	// ExitCondition is called when exiting the condition production.
	ExitCondition(c *ConditionContext)

	// ExitBoucleDo is called when exiting the boucleDo production.
	ExitBoucleDo(c *BoucleDoContext)

	// ExitBoucleFor is called when exiting the boucleFor production.
	ExitBoucleFor(c *BoucleForContext)

	// ExitLecture is called when exiting the lecture production.
	ExitLecture(c *LectureContext)

	// ExitEcriture is called when exiting the ecriture production.
	ExitEcriture(c *EcritureContext)
}
