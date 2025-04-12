// Code generated from grammar/MinisoftParser.g4 by ANTLR 4.13.2. DO NOT EDIT.

package parser // MinisoftParser

import "github.com/antlr4-go/antlr/v4"

// BaseMinisoftParserListener is a complete listener for a parse tree produced by MinisoftParser.
type BaseMinisoftParserListener struct{}

var _ MinisoftParserListener = &BaseMinisoftParserListener{}

// VisitTerminal is called when a terminal node is visited.
func (s *BaseMinisoftParserListener) VisitTerminal(node antlr.TerminalNode) {}

// VisitErrorNode is called when an error node is visited.
func (s *BaseMinisoftParserListener) VisitErrorNode(node antlr.ErrorNode) {}

// EnterEveryRule is called when any rule is entered.
func (s *BaseMinisoftParserListener) EnterEveryRule(ctx antlr.ParserRuleContext) {}

// ExitEveryRule is called when any rule is exited.
func (s *BaseMinisoftParserListener) ExitEveryRule(ctx antlr.ParserRuleContext) {}

// EnterProgram is called when production program is entered.
func (s *BaseMinisoftParserListener) EnterProgram(ctx *ProgramContext) {}

// ExitProgram is called when production program is exited.
func (s *BaseMinisoftParserListener) ExitProgram(ctx *ProgramContext) {}

// EnterBlock is called when production block is entered.
func (s *BaseMinisoftParserListener) EnterBlock(ctx *BlockContext) {}

// ExitBlock is called when production block is exited.
func (s *BaseMinisoftParserListener) ExitBlock(ctx *BlockContext) {}

// EnterDeclaration is called when production declaration is entered.
func (s *BaseMinisoftParserListener) EnterDeclaration(ctx *DeclarationContext) {}

// ExitDeclaration is called when production declaration is exited.
func (s *BaseMinisoftParserListener) ExitDeclaration(ctx *DeclarationContext) {}

// EnterDeclarationList is called when production declarationList is entered.
func (s *BaseMinisoftParserListener) EnterDeclarationList(ctx *DeclarationListContext) {}

// ExitDeclarationList is called when production declarationList is exited.
func (s *BaseMinisoftParserListener) ExitDeclarationList(ctx *DeclarationListContext) {}

// EnterParameters is called when production parameters is entered.
func (s *BaseMinisoftParserListener) EnterParameters(ctx *ParametersContext) {}

// ExitParameters is called when production parameters is exited.
func (s *BaseMinisoftParserListener) ExitParameters(ctx *ParametersContext) {}

// EnterType is called when production type is entered.
func (s *BaseMinisoftParserListener) EnterType(ctx *TypeContext) {}

// ExitType is called when production type is exited.
func (s *BaseMinisoftParserListener) ExitType(ctx *TypeContext) {}

// EnterConstant is called when production constant is entered.
func (s *BaseMinisoftParserListener) EnterConstant(ctx *ConstantContext) {}

// ExitConstant is called when production constant is exited.
func (s *BaseMinisoftParserListener) ExitConstant(ctx *ConstantContext) {}

// EnterInstructions is called when production instructions is entered.
func (s *BaseMinisoftParserListener) EnterInstructions(ctx *InstructionsContext) {}

// ExitInstructions is called when production instructions is exited.
func (s *BaseMinisoftParserListener) ExitInstructions(ctx *InstructionsContext) {}

// EnterInstruction is called when production instruction is entered.
func (s *BaseMinisoftParserListener) EnterInstruction(ctx *InstructionContext) {}

// ExitInstruction is called when production instruction is exited.
func (s *BaseMinisoftParserListener) ExitInstruction(ctx *InstructionContext) {}

// EnterAffectation is called when production affectation is entered.
func (s *BaseMinisoftParserListener) EnterAffectation(ctx *AffectationContext) {}

// ExitAffectation is called when production affectation is exited.
func (s *BaseMinisoftParserListener) ExitAffectation(ctx *AffectationContext) {}

// EnterExpression is called when production expression is entered.
func (s *BaseMinisoftParserListener) EnterExpression(ctx *ExpressionContext) {}

// ExitExpression is called when production expression is exited.
func (s *BaseMinisoftParserListener) ExitExpression(ctx *ExpressionContext) {}

// EnterLogicalOr is called when production logicalOr is entered.
func (s *BaseMinisoftParserListener) EnterLogicalOr(ctx *LogicalOrContext) {}

// ExitLogicalOr is called when production logicalOr is exited.
func (s *BaseMinisoftParserListener) ExitLogicalOr(ctx *LogicalOrContext) {}

// EnterLogicalAnd is called when production logicalAnd is entered.
func (s *BaseMinisoftParserListener) EnterLogicalAnd(ctx *LogicalAndContext) {}

// ExitLogicalAnd is called when production logicalAnd is exited.
func (s *BaseMinisoftParserListener) ExitLogicalAnd(ctx *LogicalAndContext) {}

// EnterEquality is called when production equality is entered.
func (s *BaseMinisoftParserListener) EnterEquality(ctx *EqualityContext) {}

// ExitEquality is called when production equality is exited.
func (s *BaseMinisoftParserListener) ExitEquality(ctx *EqualityContext) {}

// EnterComparison is called when production comparison is entered.
func (s *BaseMinisoftParserListener) EnterComparison(ctx *ComparisonContext) {}

// ExitComparison is called when production comparison is exited.
func (s *BaseMinisoftParserListener) ExitComparison(ctx *ComparisonContext) {}

// EnterTerme is called when production terme is entered.
func (s *BaseMinisoftParserListener) EnterTerme(ctx *TermeContext) {}

// ExitTerme is called when production terme is exited.
func (s *BaseMinisoftParserListener) ExitTerme(ctx *TermeContext) {}

// EnterFacteur is called when production facteur is entered.
func (s *BaseMinisoftParserListener) EnterFacteur(ctx *FacteurContext) {}

// ExitFacteur is called when production facteur is exited.
func (s *BaseMinisoftParserListener) ExitFacteur(ctx *FacteurContext) {}

// EnterPrimary is called when production primary is entered.
func (s *BaseMinisoftParserListener) EnterPrimary(ctx *PrimaryContext) {}

// ExitPrimary is called when production primary is exited.
func (s *BaseMinisoftParserListener) ExitPrimary(ctx *PrimaryContext) {}

// EnterCall is called when production call is entered.
func (s *BaseMinisoftParserListener) EnterCall(ctx *CallContext) {}

// ExitCall is called when production call is exited.
func (s *BaseMinisoftParserListener) ExitCall(ctx *CallContext) {}

// EnterCondition is called when production condition is entered.
func (s *BaseMinisoftParserListener) EnterCondition(ctx *ConditionContext) {}

// ExitCondition is called when production condition is exited.
func (s *BaseMinisoftParserListener) ExitCondition(ctx *ConditionContext) {}

// EnterBoucleDo is called when production boucleDo is entered.
func (s *BaseMinisoftParserListener) EnterBoucleDo(ctx *BoucleDoContext) {}

// ExitBoucleDo is called when production boucleDo is exited.
func (s *BaseMinisoftParserListener) ExitBoucleDo(ctx *BoucleDoContext) {}

// EnterBoucleFor is called when production boucleFor is entered.
func (s *BaseMinisoftParserListener) EnterBoucleFor(ctx *BoucleForContext) {}

// ExitBoucleFor is called when production boucleFor is exited.
func (s *BaseMinisoftParserListener) ExitBoucleFor(ctx *BoucleForContext) {}

// EnterLecture is called when production lecture is entered.
func (s *BaseMinisoftParserListener) EnterLecture(ctx *LectureContext) {}

// ExitLecture is called when production lecture is exited.
func (s *BaseMinisoftParserListener) ExitLecture(ctx *LectureContext) {}

// EnterEcriture is called when production ecriture is entered.
func (s *BaseMinisoftParserListener) EnterEcriture(ctx *EcritureContext) {}

// ExitEcriture is called when production ecriture is exited.
func (s *BaseMinisoftParserListener) ExitEcriture(ctx *EcritureContext) {}
