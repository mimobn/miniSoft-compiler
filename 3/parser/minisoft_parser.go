// Code generated from grammar/MinisoftParser.g4 by ANTLR 4.13.2. DO NOT EDIT.

package parser // MinisoftParser

import (
	"fmt"
	"strconv"
	"sync"

	"github.com/antlr4-go/antlr/v4"
)

// Suppress unused import errors
var _ = fmt.Printf
var _ = strconv.Itoa
var _ = sync.Once{}

type MinisoftParser struct {
	*antlr.BaseParser
}

var MinisoftParserParserStaticData struct {
	once                   sync.Once
	serializedATN          []int32
	LiteralNames           []string
	SymbolicNames          []string
	RuleNames              []string
	PredictionContextCache *antlr.PredictionContextCache
	atn                    *antlr.ATN
	decisionToDFA          []*antlr.DFA
}

func minisoftparserParserInit() {
	staticData := &MinisoftParserParserStaticData
	staticData.LiteralNames = []string{
		"", "'MainPrgrm'", "'Int'", "'Float'", "'Var'", "'let'", "'@define'",
		"'Const'", "'BeginPg'", "'EndPg'", "'if'", "'then'", "'else'", "'do'",
		"'while'", "'for'", "'from'", "'to'", "'step'", "'input'", "'output'",
		"'AND'", "'OR'", "'!'", "'+'", "'-'", "'*'", "'/'", "'>'", "'<'", "'>='",
		"'<='", "'=='", "'!='", "'='", "'{'", "'}'", "':'", "':='", "'['", "']'",
		"';'", "','", "'('", "')'", "'.'",
	}
	staticData.SymbolicNames = []string{
		"", "MAINPRGRM", "INT_TYPE", "FLOAT_TYPE", "VAR", "LET", "DEFINE", "CONST",
		"BEGIN_PROG", "END_PROG", "IF", "THEN", "ELSE", "DO", "WHILE", "FOR",
		"FROM", "TO", "STEP", "INPUT", "OUTPUT", "AND", "OR", "NOT", "PLUS",
		"MINUS", "MULT", "DIV", "GT", "LT", "GTE", "LTE", "EQ", "NEQ", "EQUALS",
		"LBRACE", "RBRACE", "COLON", "ASSIGN", "LBRACK", "RBRACK", "SEMICOLON",
		"COMMA", "LPAREN", "RPAREN", "DOT", "ID", "ENTIER_S", "REEL_S", "ENTIER",
		"REEL", "STRING", "COMMENT_SINGLE", "COMMENT_MULTI", "WS",
	}
	staticData.RuleNames = []string{
		"program", "block", "declaration", "declarationList", "type", "constant",
		"instructions", "instruction", "affectation", "expression", "logicalOr",
		"logicalAnd", "equality", "comparison", "terme", "facteur", "primary",
		"condition", "boucleDo", "boucleFor", "lecture", "ecriture",
	}
	staticData.PredictionContextCache = antlr.NewPredictionContextCache()
	staticData.serializedATN = []int32{
		4, 1, 54, 268, 2, 0, 7, 0, 2, 1, 7, 1, 2, 2, 7, 2, 2, 3, 7, 3, 2, 4, 7,
		4, 2, 5, 7, 5, 2, 6, 7, 6, 2, 7, 7, 7, 2, 8, 7, 8, 2, 9, 7, 9, 2, 10, 7,
		10, 2, 11, 7, 11, 2, 12, 7, 12, 2, 13, 7, 13, 2, 14, 7, 14, 2, 15, 7, 15,
		2, 16, 7, 16, 2, 17, 7, 17, 2, 18, 7, 18, 2, 19, 7, 19, 2, 20, 7, 20, 2,
		21, 7, 21, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 5, 0, 50, 8, 0, 10, 0, 12, 0,
		53, 9, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 1, 1, 1, 1, 1, 1, 1, 1, 2, 1,
		2, 1, 2, 1, 3, 1, 3, 1, 3, 1, 3, 1, 3, 1, 3, 1, 3, 1, 3, 1, 3, 1, 3, 1,
		3, 1, 3, 1, 3, 1, 3, 1, 3, 1, 3, 1, 3, 1, 3, 1, 3, 1, 3, 1, 3, 1, 3, 1,
		3, 1, 3, 1, 3, 1, 3, 1, 3, 3, 3, 94, 8, 3, 1, 4, 1, 4, 1, 5, 1, 5, 1, 6,
		1, 6, 1, 6, 3, 6, 103, 8, 6, 5, 6, 105, 8, 6, 10, 6, 12, 6, 108, 9, 6,
		1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7,
		3, 7, 122, 8, 7, 1, 8, 1, 8, 1, 8, 1, 8, 1, 8, 1, 8, 1, 8, 1, 8, 1, 8,
		1, 8, 3, 8, 134, 8, 8, 1, 9, 1, 9, 1, 10, 1, 10, 1, 10, 5, 10, 141, 8,
		10, 10, 10, 12, 10, 144, 9, 10, 1, 11, 1, 11, 1, 11, 5, 11, 149, 8, 11,
		10, 11, 12, 11, 152, 9, 11, 1, 12, 1, 12, 1, 12, 5, 12, 157, 8, 12, 10,
		12, 12, 12, 160, 9, 12, 1, 13, 1, 13, 1, 13, 5, 13, 165, 8, 13, 10, 13,
		12, 13, 168, 9, 13, 1, 14, 1, 14, 1, 14, 5, 14, 173, 8, 14, 10, 14, 12,
		14, 176, 9, 14, 1, 15, 1, 15, 1, 15, 5, 15, 181, 8, 15, 10, 15, 12, 15,
		184, 9, 15, 1, 16, 1, 16, 1, 16, 1, 16, 1, 16, 1, 16, 1, 16, 1, 16, 1,
		16, 1, 16, 1, 16, 1, 16, 1, 16, 1, 16, 1, 16, 1, 16, 1, 16, 1, 16, 1, 16,
		3, 16, 205, 8, 16, 1, 17, 1, 17, 1, 17, 1, 17, 1, 17, 1, 17, 1, 17, 1,
		17, 3, 17, 215, 8, 17, 1, 18, 1, 18, 1, 18, 1, 18, 1, 18, 1, 18, 1, 18,
		1, 19, 1, 19, 1, 19, 1, 19, 1, 19, 1, 19, 1, 19, 1, 19, 3, 19, 232, 8,
		19, 1, 19, 1, 19, 1, 19, 3, 19, 237, 8, 19, 1, 20, 1, 20, 1, 20, 1, 20,
		1, 20, 1, 20, 1, 20, 1, 20, 1, 20, 1, 20, 1, 20, 1, 20, 3, 20, 251, 8,
		20, 1, 21, 1, 21, 1, 21, 1, 21, 1, 21, 5, 21, 258, 8, 21, 10, 21, 12, 21,
		261, 9, 21, 1, 21, 3, 21, 264, 8, 21, 1, 21, 1, 21, 1, 21, 0, 0, 22, 0,
		2, 4, 6, 8, 10, 12, 14, 16, 18, 20, 22, 24, 26, 28, 30, 32, 34, 36, 38,
		40, 42, 0, 6, 1, 0, 2, 3, 1, 0, 47, 50, 1, 0, 32, 33, 1, 0, 28, 31, 1,
		0, 24, 25, 1, 0, 26, 27, 277, 0, 44, 1, 0, 0, 0, 2, 59, 1, 0, 0, 0, 4,
		63, 1, 0, 0, 0, 6, 93, 1, 0, 0, 0, 8, 95, 1, 0, 0, 0, 10, 97, 1, 0, 0,
		0, 12, 106, 1, 0, 0, 0, 14, 121, 1, 0, 0, 0, 16, 133, 1, 0, 0, 0, 18, 135,
		1, 0, 0, 0, 20, 137, 1, 0, 0, 0, 22, 145, 1, 0, 0, 0, 24, 153, 1, 0, 0,
		0, 26, 161, 1, 0, 0, 0, 28, 169, 1, 0, 0, 0, 30, 177, 1, 0, 0, 0, 32, 204,
		1, 0, 0, 0, 34, 206, 1, 0, 0, 0, 36, 216, 1, 0, 0, 0, 38, 223, 1, 0, 0,
		0, 40, 250, 1, 0, 0, 0, 42, 252, 1, 0, 0, 0, 44, 45, 5, 1, 0, 0, 45, 46,
		5, 46, 0, 0, 46, 47, 5, 41, 0, 0, 47, 51, 5, 4, 0, 0, 48, 50, 3, 4, 2,
		0, 49, 48, 1, 0, 0, 0, 50, 53, 1, 0, 0, 0, 51, 49, 1, 0, 0, 0, 51, 52,
		1, 0, 0, 0, 52, 54, 1, 0, 0, 0, 53, 51, 1, 0, 0, 0, 54, 55, 5, 8, 0, 0,
		55, 56, 3, 12, 6, 0, 56, 57, 5, 9, 0, 0, 57, 58, 5, 41, 0, 0, 58, 1, 1,
		0, 0, 0, 59, 60, 5, 35, 0, 0, 60, 61, 3, 12, 6, 0, 61, 62, 5, 36, 0, 0,
		62, 3, 1, 0, 0, 0, 63, 64, 3, 6, 3, 0, 64, 65, 5, 41, 0, 0, 65, 5, 1, 0,
		0, 0, 66, 67, 5, 5, 0, 0, 67, 68, 5, 46, 0, 0, 68, 69, 5, 37, 0, 0, 69,
		94, 3, 8, 4, 0, 70, 71, 5, 5, 0, 0, 71, 72, 5, 46, 0, 0, 72, 73, 5, 42,
		0, 0, 73, 74, 5, 46, 0, 0, 74, 75, 5, 37, 0, 0, 75, 94, 3, 8, 4, 0, 76,
		77, 5, 5, 0, 0, 77, 78, 5, 46, 0, 0, 78, 79, 5, 37, 0, 0, 79, 80, 5, 39,
		0, 0, 80, 81, 3, 8, 4, 0, 81, 82, 5, 41, 0, 0, 82, 83, 5, 49, 0, 0, 83,
		84, 5, 40, 0, 0, 84, 94, 1, 0, 0, 0, 85, 86, 5, 6, 0, 0, 86, 87, 5, 7,
		0, 0, 87, 88, 5, 46, 0, 0, 88, 89, 5, 37, 0, 0, 89, 90, 3, 8, 4, 0, 90,
		91, 5, 34, 0, 0, 91, 92, 3, 10, 5, 0, 92, 94, 1, 0, 0, 0, 93, 66, 1, 0,
		0, 0, 93, 70, 1, 0, 0, 0, 93, 76, 1, 0, 0, 0, 93, 85, 1, 0, 0, 0, 94, 7,
		1, 0, 0, 0, 95, 96, 7, 0, 0, 0, 96, 9, 1, 0, 0, 0, 97, 98, 7, 1, 0, 0,
		98, 11, 1, 0, 0, 0, 99, 102, 3, 14, 7, 0, 100, 103, 5, 41, 0, 0, 101, 103,
		1, 0, 0, 0, 102, 100, 1, 0, 0, 0, 102, 101, 1, 0, 0, 0, 102, 103, 1, 0,
		0, 0, 103, 105, 1, 0, 0, 0, 104, 99, 1, 0, 0, 0, 105, 108, 1, 0, 0, 0,
		106, 104, 1, 0, 0, 0, 106, 107, 1, 0, 0, 0, 107, 13, 1, 0, 0, 0, 108, 106,
		1, 0, 0, 0, 109, 110, 3, 16, 8, 0, 110, 111, 5, 41, 0, 0, 111, 122, 1,
		0, 0, 0, 112, 122, 3, 34, 17, 0, 113, 122, 3, 36, 18, 0, 114, 122, 3, 38,
		19, 0, 115, 116, 3, 40, 20, 0, 116, 117, 5, 41, 0, 0, 117, 122, 1, 0, 0,
		0, 118, 119, 3, 42, 21, 0, 119, 120, 5, 41, 0, 0, 120, 122, 1, 0, 0, 0,
		121, 109, 1, 0, 0, 0, 121, 112, 1, 0, 0, 0, 121, 113, 1, 0, 0, 0, 121,
		114, 1, 0, 0, 0, 121, 115, 1, 0, 0, 0, 121, 118, 1, 0, 0, 0, 122, 15, 1,
		0, 0, 0, 123, 124, 5, 46, 0, 0, 124, 125, 5, 38, 0, 0, 125, 134, 3, 18,
		9, 0, 126, 127, 5, 46, 0, 0, 127, 128, 5, 39, 0, 0, 128, 129, 3, 18, 9,
		0, 129, 130, 5, 40, 0, 0, 130, 131, 5, 38, 0, 0, 131, 132, 3, 18, 9, 0,
		132, 134, 1, 0, 0, 0, 133, 123, 1, 0, 0, 0, 133, 126, 1, 0, 0, 0, 134,
		17, 1, 0, 0, 0, 135, 136, 3, 20, 10, 0, 136, 19, 1, 0, 0, 0, 137, 142,
		3, 22, 11, 0, 138, 139, 5, 22, 0, 0, 139, 141, 3, 22, 11, 0, 140, 138,
		1, 0, 0, 0, 141, 144, 1, 0, 0, 0, 142, 140, 1, 0, 0, 0, 142, 143, 1, 0,
		0, 0, 143, 21, 1, 0, 0, 0, 144, 142, 1, 0, 0, 0, 145, 150, 3, 24, 12, 0,
		146, 147, 5, 21, 0, 0, 147, 149, 3, 24, 12, 0, 148, 146, 1, 0, 0, 0, 149,
		152, 1, 0, 0, 0, 150, 148, 1, 0, 0, 0, 150, 151, 1, 0, 0, 0, 151, 23, 1,
		0, 0, 0, 152, 150, 1, 0, 0, 0, 153, 158, 3, 26, 13, 0, 154, 155, 7, 2,
		0, 0, 155, 157, 3, 26, 13, 0, 156, 154, 1, 0, 0, 0, 157, 160, 1, 0, 0,
		0, 158, 156, 1, 0, 0, 0, 158, 159, 1, 0, 0, 0, 159, 25, 1, 0, 0, 0, 160,
		158, 1, 0, 0, 0, 161, 166, 3, 28, 14, 0, 162, 163, 7, 3, 0, 0, 163, 165,
		3, 28, 14, 0, 164, 162, 1, 0, 0, 0, 165, 168, 1, 0, 0, 0, 166, 164, 1,
		0, 0, 0, 166, 167, 1, 0, 0, 0, 167, 27, 1, 0, 0, 0, 168, 166, 1, 0, 0,
		0, 169, 174, 3, 30, 15, 0, 170, 171, 7, 4, 0, 0, 171, 173, 3, 30, 15, 0,
		172, 170, 1, 0, 0, 0, 173, 176, 1, 0, 0, 0, 174, 172, 1, 0, 0, 0, 174,
		175, 1, 0, 0, 0, 175, 29, 1, 0, 0, 0, 176, 174, 1, 0, 0, 0, 177, 182, 3,
		32, 16, 0, 178, 179, 7, 5, 0, 0, 179, 181, 3, 32, 16, 0, 180, 178, 1, 0,
		0, 0, 181, 184, 1, 0, 0, 0, 182, 180, 1, 0, 0, 0, 182, 183, 1, 0, 0, 0,
		183, 31, 1, 0, 0, 0, 184, 182, 1, 0, 0, 0, 185, 205, 5, 49, 0, 0, 186,
		205, 5, 50, 0, 0, 187, 205, 5, 47, 0, 0, 188, 205, 5, 48, 0, 0, 189, 205,
		5, 46, 0, 0, 190, 191, 5, 46, 0, 0, 191, 192, 5, 39, 0, 0, 192, 193, 3,
		18, 9, 0, 193, 194, 5, 40, 0, 0, 194, 205, 1, 0, 0, 0, 195, 196, 5, 43,
		0, 0, 196, 197, 3, 18, 9, 0, 197, 198, 5, 44, 0, 0, 198, 205, 1, 0, 0,
		0, 199, 200, 5, 23, 0, 0, 200, 201, 5, 43, 0, 0, 201, 202, 3, 18, 9, 0,
		202, 203, 5, 44, 0, 0, 203, 205, 1, 0, 0, 0, 204, 185, 1, 0, 0, 0, 204,
		186, 1, 0, 0, 0, 204, 187, 1, 0, 0, 0, 204, 188, 1, 0, 0, 0, 204, 189,
		1, 0, 0, 0, 204, 190, 1, 0, 0, 0, 204, 195, 1, 0, 0, 0, 204, 199, 1, 0,
		0, 0, 205, 33, 1, 0, 0, 0, 206, 207, 5, 10, 0, 0, 207, 208, 5, 43, 0, 0,
		208, 209, 3, 18, 9, 0, 209, 210, 5, 44, 0, 0, 210, 211, 5, 11, 0, 0, 211,
		214, 3, 2, 1, 0, 212, 213, 5, 12, 0, 0, 213, 215, 3, 2, 1, 0, 214, 212,
		1, 0, 0, 0, 214, 215, 1, 0, 0, 0, 215, 35, 1, 0, 0, 0, 216, 217, 5, 13,
		0, 0, 217, 218, 3, 2, 1, 0, 218, 219, 5, 14, 0, 0, 219, 220, 5, 43, 0,
		0, 220, 221, 3, 18, 9, 0, 221, 222, 5, 44, 0, 0, 222, 37, 1, 0, 0, 0, 223,
		224, 5, 15, 0, 0, 224, 225, 5, 46, 0, 0, 225, 226, 5, 16, 0, 0, 226, 227,
		3, 18, 9, 0, 227, 228, 5, 17, 0, 0, 228, 231, 3, 18, 9, 0, 229, 230, 5,
		18, 0, 0, 230, 232, 3, 18, 9, 0, 231, 229, 1, 0, 0, 0, 231, 232, 1, 0,
		0, 0, 232, 233, 1, 0, 0, 0, 233, 234, 5, 13, 0, 0, 234, 236, 3, 2, 1, 0,
		235, 237, 5, 41, 0, 0, 236, 235, 1, 0, 0, 0, 236, 237, 1, 0, 0, 0, 237,
		39, 1, 0, 0, 0, 238, 239, 5, 19, 0, 0, 239, 240, 5, 43, 0, 0, 240, 241,
		5, 46, 0, 0, 241, 251, 5, 44, 0, 0, 242, 243, 5, 19, 0, 0, 243, 244, 5,
		43, 0, 0, 244, 245, 5, 46, 0, 0, 245, 246, 5, 39, 0, 0, 246, 247, 3, 18,
		9, 0, 247, 248, 5, 40, 0, 0, 248, 249, 5, 44, 0, 0, 249, 251, 1, 0, 0,
		0, 250, 238, 1, 0, 0, 0, 250, 242, 1, 0, 0, 0, 251, 41, 1, 0, 0, 0, 252,
		253, 5, 20, 0, 0, 253, 263, 5, 43, 0, 0, 254, 259, 5, 51, 0, 0, 255, 256,
		5, 42, 0, 0, 256, 258, 3, 18, 9, 0, 257, 255, 1, 0, 0, 0, 258, 261, 1,
		0, 0, 0, 259, 257, 1, 0, 0, 0, 259, 260, 1, 0, 0, 0, 260, 264, 1, 0, 0,
		0, 261, 259, 1, 0, 0, 0, 262, 264, 3, 18, 9, 0, 263, 254, 1, 0, 0, 0, 263,
		262, 1, 0, 0, 0, 264, 265, 1, 0, 0, 0, 265, 266, 5, 44, 0, 0, 266, 43,
		1, 0, 0, 0, 19, 51, 93, 102, 106, 121, 133, 142, 150, 158, 166, 174, 182,
		204, 214, 231, 236, 250, 259, 263,
	}
	deserializer := antlr.NewATNDeserializer(nil)
	staticData.atn = deserializer.Deserialize(staticData.serializedATN)
	atn := staticData.atn
	staticData.decisionToDFA = make([]*antlr.DFA, len(atn.DecisionToState))
	decisionToDFA := staticData.decisionToDFA
	for index, state := range atn.DecisionToState {
		decisionToDFA[index] = antlr.NewDFA(state, index)
	}
}

// MinisoftParserInit initializes any static state used to implement MinisoftParser. By default the
// static state used to implement the parser is lazily initialized during the first call to
// NewMinisoftParser(). You can call this function if you wish to initialize the static state ahead
// of time.
func MinisoftParserInit() {
	staticData := &MinisoftParserParserStaticData
	staticData.once.Do(minisoftparserParserInit)
}

// NewMinisoftParser produces a new parser instance for the optional input antlr.TokenStream.
func NewMinisoftParser(input antlr.TokenStream) *MinisoftParser {
	MinisoftParserInit()
	this := new(MinisoftParser)
	this.BaseParser = antlr.NewBaseParser(input)
	staticData := &MinisoftParserParserStaticData
	this.Interpreter = antlr.NewParserATNSimulator(this, staticData.atn, staticData.decisionToDFA, staticData.PredictionContextCache)
	this.RuleNames = staticData.RuleNames
	this.LiteralNames = staticData.LiteralNames
	this.SymbolicNames = staticData.SymbolicNames
	this.GrammarFileName = "MinisoftParser.g4"

	return this
}

// MinisoftParser tokens.
const (
	MinisoftParserEOF            = antlr.TokenEOF
	MinisoftParserMAINPRGRM      = 1
	MinisoftParserINT_TYPE       = 2
	MinisoftParserFLOAT_TYPE     = 3
	MinisoftParserVAR            = 4
	MinisoftParserLET            = 5
	MinisoftParserDEFINE         = 6
	MinisoftParserCONST          = 7
	MinisoftParserBEGIN_PROG     = 8
	MinisoftParserEND_PROG       = 9
	MinisoftParserIF             = 10
	MinisoftParserTHEN           = 11
	MinisoftParserELSE           = 12
	MinisoftParserDO             = 13
	MinisoftParserWHILE          = 14
	MinisoftParserFOR            = 15
	MinisoftParserFROM           = 16
	MinisoftParserTO             = 17
	MinisoftParserSTEP           = 18
	MinisoftParserINPUT          = 19
	MinisoftParserOUTPUT         = 20
	MinisoftParserAND            = 21
	MinisoftParserOR             = 22
	MinisoftParserNOT            = 23
	MinisoftParserPLUS           = 24
	MinisoftParserMINUS          = 25
	MinisoftParserMULT           = 26
	MinisoftParserDIV            = 27
	MinisoftParserGT             = 28
	MinisoftParserLT             = 29
	MinisoftParserGTE            = 30
	MinisoftParserLTE            = 31
	MinisoftParserEQ             = 32
	MinisoftParserNEQ            = 33
	MinisoftParserEQUALS         = 34
	MinisoftParserLBRACE         = 35
	MinisoftParserRBRACE         = 36
	MinisoftParserCOLON          = 37
	MinisoftParserASSIGN         = 38
	MinisoftParserLBRACK         = 39
	MinisoftParserRBRACK         = 40
	MinisoftParserSEMICOLON      = 41
	MinisoftParserCOMMA          = 42
	MinisoftParserLPAREN         = 43
	MinisoftParserRPAREN         = 44
	MinisoftParserDOT            = 45
	MinisoftParserID             = 46
	MinisoftParserENTIER_S       = 47
	MinisoftParserREEL_S         = 48
	MinisoftParserENTIER         = 49
	MinisoftParserREEL           = 50
	MinisoftParserSTRING         = 51
	MinisoftParserCOMMENT_SINGLE = 52
	MinisoftParserCOMMENT_MULTI  = 53
	MinisoftParserWS             = 54
)

// MinisoftParser rules.
const (
	MinisoftParserRULE_program         = 0
	MinisoftParserRULE_block           = 1
	MinisoftParserRULE_declaration     = 2
	MinisoftParserRULE_declarationList = 3
	MinisoftParserRULE_type            = 4
	MinisoftParserRULE_constant        = 5
	MinisoftParserRULE_instructions    = 6
	MinisoftParserRULE_instruction     = 7
	MinisoftParserRULE_affectation     = 8
	MinisoftParserRULE_expression      = 9
	MinisoftParserRULE_logicalOr       = 10
	MinisoftParserRULE_logicalAnd      = 11
	MinisoftParserRULE_equality        = 12
	MinisoftParserRULE_comparison      = 13
	MinisoftParserRULE_terme           = 14
	MinisoftParserRULE_facteur         = 15
	MinisoftParserRULE_primary         = 16
	MinisoftParserRULE_condition       = 17
	MinisoftParserRULE_boucleDo        = 18
	MinisoftParserRULE_boucleFor       = 19
	MinisoftParserRULE_lecture         = 20
	MinisoftParserRULE_ecriture        = 21
)

// IProgramContext is an interface to support dynamic dispatch.
type IProgramContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	MAINPRGRM() antlr.TerminalNode
	ID() antlr.TerminalNode
	AllSEMICOLON() []antlr.TerminalNode
	SEMICOLON(i int) antlr.TerminalNode
	VAR() antlr.TerminalNode
	BEGIN_PROG() antlr.TerminalNode
	Instructions() IInstructionsContext
	END_PROG() antlr.TerminalNode
	AllDeclaration() []IDeclarationContext
	Declaration(i int) IDeclarationContext

	// IsProgramContext differentiates from other interfaces.
	IsProgramContext()
}

type ProgramContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyProgramContext() *ProgramContext {
	var p = new(ProgramContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = MinisoftParserRULE_program
	return p
}

func InitEmptyProgramContext(p *ProgramContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = MinisoftParserRULE_program
}

func (*ProgramContext) IsProgramContext() {}

func NewProgramContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *ProgramContext {
	var p = new(ProgramContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = MinisoftParserRULE_program

	return p
}

func (s *ProgramContext) GetParser() antlr.Parser { return s.parser }

func (s *ProgramContext) MAINPRGRM() antlr.TerminalNode {
	return s.GetToken(MinisoftParserMAINPRGRM, 0)
}

func (s *ProgramContext) ID() antlr.TerminalNode {
	return s.GetToken(MinisoftParserID, 0)
}

func (s *ProgramContext) AllSEMICOLON() []antlr.TerminalNode {
	return s.GetTokens(MinisoftParserSEMICOLON)
}

func (s *ProgramContext) SEMICOLON(i int) antlr.TerminalNode {
	return s.GetToken(MinisoftParserSEMICOLON, i)
}

func (s *ProgramContext) VAR() antlr.TerminalNode {
	return s.GetToken(MinisoftParserVAR, 0)
}

func (s *ProgramContext) BEGIN_PROG() antlr.TerminalNode {
	return s.GetToken(MinisoftParserBEGIN_PROG, 0)
}

func (s *ProgramContext) Instructions() IInstructionsContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IInstructionsContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IInstructionsContext)
}

func (s *ProgramContext) END_PROG() antlr.TerminalNode {
	return s.GetToken(MinisoftParserEND_PROG, 0)
}

func (s *ProgramContext) AllDeclaration() []IDeclarationContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IDeclarationContext); ok {
			len++
		}
	}

	tst := make([]IDeclarationContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IDeclarationContext); ok {
			tst[i] = t.(IDeclarationContext)
			i++
		}
	}

	return tst
}

func (s *ProgramContext) Declaration(i int) IDeclarationContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IDeclarationContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IDeclarationContext)
}

func (s *ProgramContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ProgramContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *ProgramContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(MinisoftParserListener); ok {
		listenerT.EnterProgram(s)
	}
}

func (s *ProgramContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(MinisoftParserListener); ok {
		listenerT.ExitProgram(s)
	}
}

func (p *MinisoftParser) Program() (localctx IProgramContext) {
	localctx = NewProgramContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 0, MinisoftParserRULE_program)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(44)
		p.Match(MinisoftParserMAINPRGRM)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(45)
		p.Match(MinisoftParserID)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(46)
		p.Match(MinisoftParserSEMICOLON)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(47)
		p.Match(MinisoftParserVAR)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	p.SetState(51)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	for _la == MinisoftParserLET || _la == MinisoftParserDEFINE {
		{
			p.SetState(48)
			p.Declaration()
		}

		p.SetState(53)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)
	}
	{
		p.SetState(54)
		p.Match(MinisoftParserBEGIN_PROG)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(55)
		p.Instructions()
	}
	{
		p.SetState(56)
		p.Match(MinisoftParserEND_PROG)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(57)
		p.Match(MinisoftParserSEMICOLON)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IBlockContext is an interface to support dynamic dispatch.
type IBlockContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	LBRACE() antlr.TerminalNode
	Instructions() IInstructionsContext
	RBRACE() antlr.TerminalNode

	// IsBlockContext differentiates from other interfaces.
	IsBlockContext()
}

type BlockContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyBlockContext() *BlockContext {
	var p = new(BlockContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = MinisoftParserRULE_block
	return p
}

func InitEmptyBlockContext(p *BlockContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = MinisoftParserRULE_block
}

func (*BlockContext) IsBlockContext() {}

func NewBlockContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *BlockContext {
	var p = new(BlockContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = MinisoftParserRULE_block

	return p
}

func (s *BlockContext) GetParser() antlr.Parser { return s.parser }

func (s *BlockContext) LBRACE() antlr.TerminalNode {
	return s.GetToken(MinisoftParserLBRACE, 0)
}

func (s *BlockContext) Instructions() IInstructionsContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IInstructionsContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IInstructionsContext)
}

func (s *BlockContext) RBRACE() antlr.TerminalNode {
	return s.GetToken(MinisoftParserRBRACE, 0)
}

func (s *BlockContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *BlockContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *BlockContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(MinisoftParserListener); ok {
		listenerT.EnterBlock(s)
	}
}

func (s *BlockContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(MinisoftParserListener); ok {
		listenerT.ExitBlock(s)
	}
}

func (p *MinisoftParser) Block() (localctx IBlockContext) {
	localctx = NewBlockContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 2, MinisoftParserRULE_block)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(59)
		p.Match(MinisoftParserLBRACE)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(60)
		p.Instructions()
	}
	{
		p.SetState(61)
		p.Match(MinisoftParserRBRACE)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IDeclarationContext is an interface to support dynamic dispatch.
type IDeclarationContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	DeclarationList() IDeclarationListContext
	SEMICOLON() antlr.TerminalNode

	// IsDeclarationContext differentiates from other interfaces.
	IsDeclarationContext()
}

type DeclarationContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyDeclarationContext() *DeclarationContext {
	var p = new(DeclarationContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = MinisoftParserRULE_declaration
	return p
}

func InitEmptyDeclarationContext(p *DeclarationContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = MinisoftParserRULE_declaration
}

func (*DeclarationContext) IsDeclarationContext() {}

func NewDeclarationContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *DeclarationContext {
	var p = new(DeclarationContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = MinisoftParserRULE_declaration

	return p
}

func (s *DeclarationContext) GetParser() antlr.Parser { return s.parser }

func (s *DeclarationContext) DeclarationList() IDeclarationListContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IDeclarationListContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IDeclarationListContext)
}

func (s *DeclarationContext) SEMICOLON() antlr.TerminalNode {
	return s.GetToken(MinisoftParserSEMICOLON, 0)
}

func (s *DeclarationContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *DeclarationContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *DeclarationContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(MinisoftParserListener); ok {
		listenerT.EnterDeclaration(s)
	}
}

func (s *DeclarationContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(MinisoftParserListener); ok {
		listenerT.ExitDeclaration(s)
	}
}

func (p *MinisoftParser) Declaration() (localctx IDeclarationContext) {
	localctx = NewDeclarationContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 4, MinisoftParserRULE_declaration)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(63)
		p.DeclarationList()
	}
	{
		p.SetState(64)
		p.Match(MinisoftParserSEMICOLON)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IDeclarationListContext is an interface to support dynamic dispatch.
type IDeclarationListContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	LET() antlr.TerminalNode
	AllID() []antlr.TerminalNode
	ID(i int) antlr.TerminalNode
	COLON() antlr.TerminalNode
	Type_() ITypeContext
	COMMA() antlr.TerminalNode
	LBRACK() antlr.TerminalNode
	SEMICOLON() antlr.TerminalNode
	ENTIER() antlr.TerminalNode
	RBRACK() antlr.TerminalNode
	DEFINE() antlr.TerminalNode
	CONST() antlr.TerminalNode
	EQUALS() antlr.TerminalNode
	Constant() IConstantContext

	// IsDeclarationListContext differentiates from other interfaces.
	IsDeclarationListContext()
}

type DeclarationListContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyDeclarationListContext() *DeclarationListContext {
	var p = new(DeclarationListContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = MinisoftParserRULE_declarationList
	return p
}

func InitEmptyDeclarationListContext(p *DeclarationListContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = MinisoftParserRULE_declarationList
}

func (*DeclarationListContext) IsDeclarationListContext() {}

func NewDeclarationListContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *DeclarationListContext {
	var p = new(DeclarationListContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = MinisoftParserRULE_declarationList

	return p
}

func (s *DeclarationListContext) GetParser() antlr.Parser { return s.parser }

func (s *DeclarationListContext) LET() antlr.TerminalNode {
	return s.GetToken(MinisoftParserLET, 0)
}

func (s *DeclarationListContext) AllID() []antlr.TerminalNode {
	return s.GetTokens(MinisoftParserID)
}

func (s *DeclarationListContext) ID(i int) antlr.TerminalNode {
	return s.GetToken(MinisoftParserID, i)
}

func (s *DeclarationListContext) COLON() antlr.TerminalNode {
	return s.GetToken(MinisoftParserCOLON, 0)
}

func (s *DeclarationListContext) Type_() ITypeContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ITypeContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(ITypeContext)
}

func (s *DeclarationListContext) COMMA() antlr.TerminalNode {
	return s.GetToken(MinisoftParserCOMMA, 0)
}

func (s *DeclarationListContext) LBRACK() antlr.TerminalNode {
	return s.GetToken(MinisoftParserLBRACK, 0)
}

func (s *DeclarationListContext) SEMICOLON() antlr.TerminalNode {
	return s.GetToken(MinisoftParserSEMICOLON, 0)
}

func (s *DeclarationListContext) ENTIER() antlr.TerminalNode {
	return s.GetToken(MinisoftParserENTIER, 0)
}

func (s *DeclarationListContext) RBRACK() antlr.TerminalNode {
	return s.GetToken(MinisoftParserRBRACK, 0)
}

func (s *DeclarationListContext) DEFINE() antlr.TerminalNode {
	return s.GetToken(MinisoftParserDEFINE, 0)
}

func (s *DeclarationListContext) CONST() antlr.TerminalNode {
	return s.GetToken(MinisoftParserCONST, 0)
}

func (s *DeclarationListContext) EQUALS() antlr.TerminalNode {
	return s.GetToken(MinisoftParserEQUALS, 0)
}

func (s *DeclarationListContext) Constant() IConstantContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IConstantContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IConstantContext)
}

func (s *DeclarationListContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *DeclarationListContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *DeclarationListContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(MinisoftParserListener); ok {
		listenerT.EnterDeclarationList(s)
	}
}

func (s *DeclarationListContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(MinisoftParserListener); ok {
		listenerT.ExitDeclarationList(s)
	}
}

func (p *MinisoftParser) DeclarationList() (localctx IDeclarationListContext) {
	localctx = NewDeclarationListContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 6, MinisoftParserRULE_declarationList)
	p.SetState(93)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}

	switch p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 1, p.GetParserRuleContext()) {
	case 1:
		p.EnterOuterAlt(localctx, 1)
		{
			p.SetState(66)
			p.Match(MinisoftParserLET)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(67)
			p.Match(MinisoftParserID)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(68)
			p.Match(MinisoftParserCOLON)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(69)
			p.Type_()
		}

	case 2:
		p.EnterOuterAlt(localctx, 2)
		{
			p.SetState(70)
			p.Match(MinisoftParserLET)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(71)
			p.Match(MinisoftParserID)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(72)
			p.Match(MinisoftParserCOMMA)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(73)
			p.Match(MinisoftParserID)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(74)
			p.Match(MinisoftParserCOLON)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(75)
			p.Type_()
		}

	case 3:
		p.EnterOuterAlt(localctx, 3)
		{
			p.SetState(76)
			p.Match(MinisoftParserLET)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(77)
			p.Match(MinisoftParserID)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(78)
			p.Match(MinisoftParserCOLON)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(79)
			p.Match(MinisoftParserLBRACK)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(80)
			p.Type_()
		}
		{
			p.SetState(81)
			p.Match(MinisoftParserSEMICOLON)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(82)
			p.Match(MinisoftParserENTIER)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(83)
			p.Match(MinisoftParserRBRACK)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case 4:
		p.EnterOuterAlt(localctx, 4)
		{
			p.SetState(85)
			p.Match(MinisoftParserDEFINE)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(86)
			p.Match(MinisoftParserCONST)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(87)
			p.Match(MinisoftParserID)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(88)
			p.Match(MinisoftParserCOLON)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(89)
			p.Type_()
		}
		{
			p.SetState(90)
			p.Match(MinisoftParserEQUALS)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(91)
			p.Constant()
		}

	case antlr.ATNInvalidAltNumber:
		goto errorExit
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// ITypeContext is an interface to support dynamic dispatch.
type ITypeContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	INT_TYPE() antlr.TerminalNode
	FLOAT_TYPE() antlr.TerminalNode

	// IsTypeContext differentiates from other interfaces.
	IsTypeContext()
}

type TypeContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyTypeContext() *TypeContext {
	var p = new(TypeContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = MinisoftParserRULE_type
	return p
}

func InitEmptyTypeContext(p *TypeContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = MinisoftParserRULE_type
}

func (*TypeContext) IsTypeContext() {}

func NewTypeContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *TypeContext {
	var p = new(TypeContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = MinisoftParserRULE_type

	return p
}

func (s *TypeContext) GetParser() antlr.Parser { return s.parser }

func (s *TypeContext) INT_TYPE() antlr.TerminalNode {
	return s.GetToken(MinisoftParserINT_TYPE, 0)
}

func (s *TypeContext) FLOAT_TYPE() antlr.TerminalNode {
	return s.GetToken(MinisoftParserFLOAT_TYPE, 0)
}

func (s *TypeContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *TypeContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *TypeContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(MinisoftParserListener); ok {
		listenerT.EnterType(s)
	}
}

func (s *TypeContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(MinisoftParserListener); ok {
		listenerT.ExitType(s)
	}
}

func (p *MinisoftParser) Type_() (localctx ITypeContext) {
	localctx = NewTypeContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 8, MinisoftParserRULE_type)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(95)
		_la = p.GetTokenStream().LA(1)

		if !(_la == MinisoftParserINT_TYPE || _la == MinisoftParserFLOAT_TYPE) {
			p.GetErrorHandler().RecoverInline(p)
		} else {
			p.GetErrorHandler().ReportMatch(p)
			p.Consume()
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IConstantContext is an interface to support dynamic dispatch.
type IConstantContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	ENTIER() antlr.TerminalNode
	REEL() antlr.TerminalNode
	ENTIER_S() antlr.TerminalNode
	REEL_S() antlr.TerminalNode

	// IsConstantContext differentiates from other interfaces.
	IsConstantContext()
}

type ConstantContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyConstantContext() *ConstantContext {
	var p = new(ConstantContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = MinisoftParserRULE_constant
	return p
}

func InitEmptyConstantContext(p *ConstantContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = MinisoftParserRULE_constant
}

func (*ConstantContext) IsConstantContext() {}

func NewConstantContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *ConstantContext {
	var p = new(ConstantContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = MinisoftParserRULE_constant

	return p
}

func (s *ConstantContext) GetParser() antlr.Parser { return s.parser }

func (s *ConstantContext) ENTIER() antlr.TerminalNode {
	return s.GetToken(MinisoftParserENTIER, 0)
}

func (s *ConstantContext) REEL() antlr.TerminalNode {
	return s.GetToken(MinisoftParserREEL, 0)
}

func (s *ConstantContext) ENTIER_S() antlr.TerminalNode {
	return s.GetToken(MinisoftParserENTIER_S, 0)
}

func (s *ConstantContext) REEL_S() antlr.TerminalNode {
	return s.GetToken(MinisoftParserREEL_S, 0)
}

func (s *ConstantContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ConstantContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *ConstantContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(MinisoftParserListener); ok {
		listenerT.EnterConstant(s)
	}
}

func (s *ConstantContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(MinisoftParserListener); ok {
		listenerT.ExitConstant(s)
	}
}

func (p *MinisoftParser) Constant() (localctx IConstantContext) {
	localctx = NewConstantContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 10, MinisoftParserRULE_constant)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(97)
		_la = p.GetTokenStream().LA(1)

		if !((int64(_la) & ^0x3f) == 0 && ((int64(1)<<_la)&2111062325329920) != 0) {
			p.GetErrorHandler().RecoverInline(p)
		} else {
			p.GetErrorHandler().ReportMatch(p)
			p.Consume()
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IInstructionsContext is an interface to support dynamic dispatch.
type IInstructionsContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	AllInstruction() []IInstructionContext
	Instruction(i int) IInstructionContext
	AllSEMICOLON() []antlr.TerminalNode
	SEMICOLON(i int) antlr.TerminalNode

	// IsInstructionsContext differentiates from other interfaces.
	IsInstructionsContext()
}

type InstructionsContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyInstructionsContext() *InstructionsContext {
	var p = new(InstructionsContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = MinisoftParserRULE_instructions
	return p
}

func InitEmptyInstructionsContext(p *InstructionsContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = MinisoftParserRULE_instructions
}

func (*InstructionsContext) IsInstructionsContext() {}

func NewInstructionsContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *InstructionsContext {
	var p = new(InstructionsContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = MinisoftParserRULE_instructions

	return p
}

func (s *InstructionsContext) GetParser() antlr.Parser { return s.parser }

func (s *InstructionsContext) AllInstruction() []IInstructionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IInstructionContext); ok {
			len++
		}
	}

	tst := make([]IInstructionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IInstructionContext); ok {
			tst[i] = t.(IInstructionContext)
			i++
		}
	}

	return tst
}

func (s *InstructionsContext) Instruction(i int) IInstructionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IInstructionContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IInstructionContext)
}

func (s *InstructionsContext) AllSEMICOLON() []antlr.TerminalNode {
	return s.GetTokens(MinisoftParserSEMICOLON)
}

func (s *InstructionsContext) SEMICOLON(i int) antlr.TerminalNode {
	return s.GetToken(MinisoftParserSEMICOLON, i)
}

func (s *InstructionsContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *InstructionsContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *InstructionsContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(MinisoftParserListener); ok {
		listenerT.EnterInstructions(s)
	}
}

func (s *InstructionsContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(MinisoftParserListener); ok {
		listenerT.ExitInstructions(s)
	}
}

func (p *MinisoftParser) Instructions() (localctx IInstructionsContext) {
	localctx = NewInstructionsContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 12, MinisoftParserRULE_instructions)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	p.SetState(106)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	for (int64(_la) & ^0x3f) == 0 && ((int64(1)<<_la)&70368745792512) != 0 {
		{
			p.SetState(99)
			p.Instruction()
		}
		p.SetState(102)
		p.GetErrorHandler().Sync(p)

		if p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 2, p.GetParserRuleContext()) == 1 {
			{
				p.SetState(100)
				p.Match(MinisoftParserSEMICOLON)
				if p.HasError() {
					// Recognition error - abort rule
					goto errorExit
				}
			}

		} else if p.HasError() { // JIM
			goto errorExit
		} else if p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 2, p.GetParserRuleContext()) == 2 {
		} else if p.HasError() { // JIM
			goto errorExit
		}

		p.SetState(108)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IInstructionContext is an interface to support dynamic dispatch.
type IInstructionContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	Affectation() IAffectationContext
	SEMICOLON() antlr.TerminalNode
	Condition() IConditionContext
	BoucleDo() IBoucleDoContext
	BoucleFor() IBoucleForContext
	Lecture() ILectureContext
	Ecriture() IEcritureContext

	// IsInstructionContext differentiates from other interfaces.
	IsInstructionContext()
}

type InstructionContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyInstructionContext() *InstructionContext {
	var p = new(InstructionContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = MinisoftParserRULE_instruction
	return p
}

func InitEmptyInstructionContext(p *InstructionContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = MinisoftParserRULE_instruction
}

func (*InstructionContext) IsInstructionContext() {}

func NewInstructionContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *InstructionContext {
	var p = new(InstructionContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = MinisoftParserRULE_instruction

	return p
}

func (s *InstructionContext) GetParser() antlr.Parser { return s.parser }

func (s *InstructionContext) Affectation() IAffectationContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IAffectationContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IAffectationContext)
}

func (s *InstructionContext) SEMICOLON() antlr.TerminalNode {
	return s.GetToken(MinisoftParserSEMICOLON, 0)
}

func (s *InstructionContext) Condition() IConditionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IConditionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IConditionContext)
}

func (s *InstructionContext) BoucleDo() IBoucleDoContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IBoucleDoContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IBoucleDoContext)
}

func (s *InstructionContext) BoucleFor() IBoucleForContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IBoucleForContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IBoucleForContext)
}

func (s *InstructionContext) Lecture() ILectureContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ILectureContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(ILectureContext)
}

func (s *InstructionContext) Ecriture() IEcritureContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IEcritureContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IEcritureContext)
}

func (s *InstructionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *InstructionContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *InstructionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(MinisoftParserListener); ok {
		listenerT.EnterInstruction(s)
	}
}

func (s *InstructionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(MinisoftParserListener); ok {
		listenerT.ExitInstruction(s)
	}
}

func (p *MinisoftParser) Instruction() (localctx IInstructionContext) {
	localctx = NewInstructionContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 14, MinisoftParserRULE_instruction)
	p.SetState(121)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}

	switch p.GetTokenStream().LA(1) {
	case MinisoftParserID:
		p.EnterOuterAlt(localctx, 1)
		{
			p.SetState(109)
			p.Affectation()
		}
		{
			p.SetState(110)
			p.Match(MinisoftParserSEMICOLON)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case MinisoftParserIF:
		p.EnterOuterAlt(localctx, 2)
		{
			p.SetState(112)
			p.Condition()
		}

	case MinisoftParserDO:
		p.EnterOuterAlt(localctx, 3)
		{
			p.SetState(113)
			p.BoucleDo()
		}

	case MinisoftParserFOR:
		p.EnterOuterAlt(localctx, 4)
		{
			p.SetState(114)
			p.BoucleFor()
		}

	case MinisoftParserINPUT:
		p.EnterOuterAlt(localctx, 5)
		{
			p.SetState(115)
			p.Lecture()
		}
		{
			p.SetState(116)
			p.Match(MinisoftParserSEMICOLON)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case MinisoftParserOUTPUT:
		p.EnterOuterAlt(localctx, 6)
		{
			p.SetState(118)
			p.Ecriture()
		}
		{
			p.SetState(119)
			p.Match(MinisoftParserSEMICOLON)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	default:
		p.SetError(antlr.NewNoViableAltException(p, nil, nil, nil, nil, nil))
		goto errorExit
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IAffectationContext is an interface to support dynamic dispatch.
type IAffectationContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	ID() antlr.TerminalNode
	ASSIGN() antlr.TerminalNode
	AllExpression() []IExpressionContext
	Expression(i int) IExpressionContext
	LBRACK() antlr.TerminalNode
	RBRACK() antlr.TerminalNode

	// IsAffectationContext differentiates from other interfaces.
	IsAffectationContext()
}

type AffectationContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyAffectationContext() *AffectationContext {
	var p = new(AffectationContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = MinisoftParserRULE_affectation
	return p
}

func InitEmptyAffectationContext(p *AffectationContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = MinisoftParserRULE_affectation
}

func (*AffectationContext) IsAffectationContext() {}

func NewAffectationContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *AffectationContext {
	var p = new(AffectationContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = MinisoftParserRULE_affectation

	return p
}

func (s *AffectationContext) GetParser() antlr.Parser { return s.parser }

func (s *AffectationContext) ID() antlr.TerminalNode {
	return s.GetToken(MinisoftParserID, 0)
}

func (s *AffectationContext) ASSIGN() antlr.TerminalNode {
	return s.GetToken(MinisoftParserASSIGN, 0)
}

func (s *AffectationContext) AllExpression() []IExpressionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IExpressionContext); ok {
			len++
		}
	}

	tst := make([]IExpressionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IExpressionContext); ok {
			tst[i] = t.(IExpressionContext)
			i++
		}
	}

	return tst
}

func (s *AffectationContext) Expression(i int) IExpressionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *AffectationContext) LBRACK() antlr.TerminalNode {
	return s.GetToken(MinisoftParserLBRACK, 0)
}

func (s *AffectationContext) RBRACK() antlr.TerminalNode {
	return s.GetToken(MinisoftParserRBRACK, 0)
}

func (s *AffectationContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *AffectationContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *AffectationContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(MinisoftParserListener); ok {
		listenerT.EnterAffectation(s)
	}
}

func (s *AffectationContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(MinisoftParserListener); ok {
		listenerT.ExitAffectation(s)
	}
}

func (p *MinisoftParser) Affectation() (localctx IAffectationContext) {
	localctx = NewAffectationContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 16, MinisoftParserRULE_affectation)
	p.SetState(133)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}

	switch p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 5, p.GetParserRuleContext()) {
	case 1:
		p.EnterOuterAlt(localctx, 1)
		{
			p.SetState(123)
			p.Match(MinisoftParserID)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(124)
			p.Match(MinisoftParserASSIGN)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(125)
			p.Expression()
		}

	case 2:
		p.EnterOuterAlt(localctx, 2)
		{
			p.SetState(126)
			p.Match(MinisoftParserID)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(127)
			p.Match(MinisoftParserLBRACK)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(128)
			p.Expression()
		}
		{
			p.SetState(129)
			p.Match(MinisoftParserRBRACK)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(130)
			p.Match(MinisoftParserASSIGN)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(131)
			p.Expression()
		}

	case antlr.ATNInvalidAltNumber:
		goto errorExit
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IExpressionContext is an interface to support dynamic dispatch.
type IExpressionContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	LogicalOr() ILogicalOrContext

	// IsExpressionContext differentiates from other interfaces.
	IsExpressionContext()
}

type ExpressionContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyExpressionContext() *ExpressionContext {
	var p = new(ExpressionContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = MinisoftParserRULE_expression
	return p
}

func InitEmptyExpressionContext(p *ExpressionContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = MinisoftParserRULE_expression
}

func (*ExpressionContext) IsExpressionContext() {}

func NewExpressionContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *ExpressionContext {
	var p = new(ExpressionContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = MinisoftParserRULE_expression

	return p
}

func (s *ExpressionContext) GetParser() antlr.Parser { return s.parser }

func (s *ExpressionContext) LogicalOr() ILogicalOrContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ILogicalOrContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(ILogicalOrContext)
}

func (s *ExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ExpressionContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *ExpressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(MinisoftParserListener); ok {
		listenerT.EnterExpression(s)
	}
}

func (s *ExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(MinisoftParserListener); ok {
		listenerT.ExitExpression(s)
	}
}

func (p *MinisoftParser) Expression() (localctx IExpressionContext) {
	localctx = NewExpressionContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 18, MinisoftParserRULE_expression)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(135)
		p.LogicalOr()
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// ILogicalOrContext is an interface to support dynamic dispatch.
type ILogicalOrContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	AllLogicalAnd() []ILogicalAndContext
	LogicalAnd(i int) ILogicalAndContext
	AllOR() []antlr.TerminalNode
	OR(i int) antlr.TerminalNode

	// IsLogicalOrContext differentiates from other interfaces.
	IsLogicalOrContext()
}

type LogicalOrContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyLogicalOrContext() *LogicalOrContext {
	var p = new(LogicalOrContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = MinisoftParserRULE_logicalOr
	return p
}

func InitEmptyLogicalOrContext(p *LogicalOrContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = MinisoftParserRULE_logicalOr
}

func (*LogicalOrContext) IsLogicalOrContext() {}

func NewLogicalOrContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *LogicalOrContext {
	var p = new(LogicalOrContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = MinisoftParserRULE_logicalOr

	return p
}

func (s *LogicalOrContext) GetParser() antlr.Parser { return s.parser }

func (s *LogicalOrContext) AllLogicalAnd() []ILogicalAndContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(ILogicalAndContext); ok {
			len++
		}
	}

	tst := make([]ILogicalAndContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(ILogicalAndContext); ok {
			tst[i] = t.(ILogicalAndContext)
			i++
		}
	}

	return tst
}

func (s *LogicalOrContext) LogicalAnd(i int) ILogicalAndContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ILogicalAndContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(ILogicalAndContext)
}

func (s *LogicalOrContext) AllOR() []antlr.TerminalNode {
	return s.GetTokens(MinisoftParserOR)
}

func (s *LogicalOrContext) OR(i int) antlr.TerminalNode {
	return s.GetToken(MinisoftParserOR, i)
}

func (s *LogicalOrContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *LogicalOrContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *LogicalOrContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(MinisoftParserListener); ok {
		listenerT.EnterLogicalOr(s)
	}
}

func (s *LogicalOrContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(MinisoftParserListener); ok {
		listenerT.ExitLogicalOr(s)
	}
}

func (p *MinisoftParser) LogicalOr() (localctx ILogicalOrContext) {
	localctx = NewLogicalOrContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 20, MinisoftParserRULE_logicalOr)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(137)
		p.LogicalAnd()
	}
	p.SetState(142)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	for _la == MinisoftParserOR {
		{
			p.SetState(138)
			p.Match(MinisoftParserOR)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(139)
			p.LogicalAnd()
		}

		p.SetState(144)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// ILogicalAndContext is an interface to support dynamic dispatch.
type ILogicalAndContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	AllEquality() []IEqualityContext
	Equality(i int) IEqualityContext
	AllAND() []antlr.TerminalNode
	AND(i int) antlr.TerminalNode

	// IsLogicalAndContext differentiates from other interfaces.
	IsLogicalAndContext()
}

type LogicalAndContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyLogicalAndContext() *LogicalAndContext {
	var p = new(LogicalAndContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = MinisoftParserRULE_logicalAnd
	return p
}

func InitEmptyLogicalAndContext(p *LogicalAndContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = MinisoftParserRULE_logicalAnd
}

func (*LogicalAndContext) IsLogicalAndContext() {}

func NewLogicalAndContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *LogicalAndContext {
	var p = new(LogicalAndContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = MinisoftParserRULE_logicalAnd

	return p
}

func (s *LogicalAndContext) GetParser() antlr.Parser { return s.parser }

func (s *LogicalAndContext) AllEquality() []IEqualityContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IEqualityContext); ok {
			len++
		}
	}

	tst := make([]IEqualityContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IEqualityContext); ok {
			tst[i] = t.(IEqualityContext)
			i++
		}
	}

	return tst
}

func (s *LogicalAndContext) Equality(i int) IEqualityContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IEqualityContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IEqualityContext)
}

func (s *LogicalAndContext) AllAND() []antlr.TerminalNode {
	return s.GetTokens(MinisoftParserAND)
}

func (s *LogicalAndContext) AND(i int) antlr.TerminalNode {
	return s.GetToken(MinisoftParserAND, i)
}

func (s *LogicalAndContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *LogicalAndContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *LogicalAndContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(MinisoftParserListener); ok {
		listenerT.EnterLogicalAnd(s)
	}
}

func (s *LogicalAndContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(MinisoftParserListener); ok {
		listenerT.ExitLogicalAnd(s)
	}
}

func (p *MinisoftParser) LogicalAnd() (localctx ILogicalAndContext) {
	localctx = NewLogicalAndContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 22, MinisoftParserRULE_logicalAnd)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(145)
		p.Equality()
	}
	p.SetState(150)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	for _la == MinisoftParserAND {
		{
			p.SetState(146)
			p.Match(MinisoftParserAND)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(147)
			p.Equality()
		}

		p.SetState(152)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IEqualityContext is an interface to support dynamic dispatch.
type IEqualityContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	AllComparison() []IComparisonContext
	Comparison(i int) IComparisonContext
	AllEQ() []antlr.TerminalNode
	EQ(i int) antlr.TerminalNode
	AllNEQ() []antlr.TerminalNode
	NEQ(i int) antlr.TerminalNode

	// IsEqualityContext differentiates from other interfaces.
	IsEqualityContext()
}

type EqualityContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyEqualityContext() *EqualityContext {
	var p = new(EqualityContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = MinisoftParserRULE_equality
	return p
}

func InitEmptyEqualityContext(p *EqualityContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = MinisoftParserRULE_equality
}

func (*EqualityContext) IsEqualityContext() {}

func NewEqualityContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *EqualityContext {
	var p = new(EqualityContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = MinisoftParserRULE_equality

	return p
}

func (s *EqualityContext) GetParser() antlr.Parser { return s.parser }

func (s *EqualityContext) AllComparison() []IComparisonContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IComparisonContext); ok {
			len++
		}
	}

	tst := make([]IComparisonContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IComparisonContext); ok {
			tst[i] = t.(IComparisonContext)
			i++
		}
	}

	return tst
}

func (s *EqualityContext) Comparison(i int) IComparisonContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IComparisonContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IComparisonContext)
}

func (s *EqualityContext) AllEQ() []antlr.TerminalNode {
	return s.GetTokens(MinisoftParserEQ)
}

func (s *EqualityContext) EQ(i int) antlr.TerminalNode {
	return s.GetToken(MinisoftParserEQ, i)
}

func (s *EqualityContext) AllNEQ() []antlr.TerminalNode {
	return s.GetTokens(MinisoftParserNEQ)
}

func (s *EqualityContext) NEQ(i int) antlr.TerminalNode {
	return s.GetToken(MinisoftParserNEQ, i)
}

func (s *EqualityContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *EqualityContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *EqualityContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(MinisoftParserListener); ok {
		listenerT.EnterEquality(s)
	}
}

func (s *EqualityContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(MinisoftParserListener); ok {
		listenerT.ExitEquality(s)
	}
}

func (p *MinisoftParser) Equality() (localctx IEqualityContext) {
	localctx = NewEqualityContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 24, MinisoftParserRULE_equality)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(153)
		p.Comparison()
	}
	p.SetState(158)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	for _la == MinisoftParserEQ || _la == MinisoftParserNEQ {
		{
			p.SetState(154)
			_la = p.GetTokenStream().LA(1)

			if !(_la == MinisoftParserEQ || _la == MinisoftParserNEQ) {
				p.GetErrorHandler().RecoverInline(p)
			} else {
				p.GetErrorHandler().ReportMatch(p)
				p.Consume()
			}
		}
		{
			p.SetState(155)
			p.Comparison()
		}

		p.SetState(160)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IComparisonContext is an interface to support dynamic dispatch.
type IComparisonContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	AllTerme() []ITermeContext
	Terme(i int) ITermeContext
	AllLT() []antlr.TerminalNode
	LT(i int) antlr.TerminalNode
	AllGT() []antlr.TerminalNode
	GT(i int) antlr.TerminalNode
	AllLTE() []antlr.TerminalNode
	LTE(i int) antlr.TerminalNode
	AllGTE() []antlr.TerminalNode
	GTE(i int) antlr.TerminalNode

	// IsComparisonContext differentiates from other interfaces.
	IsComparisonContext()
}

type ComparisonContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyComparisonContext() *ComparisonContext {
	var p = new(ComparisonContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = MinisoftParserRULE_comparison
	return p
}

func InitEmptyComparisonContext(p *ComparisonContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = MinisoftParserRULE_comparison
}

func (*ComparisonContext) IsComparisonContext() {}

func NewComparisonContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *ComparisonContext {
	var p = new(ComparisonContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = MinisoftParserRULE_comparison

	return p
}

func (s *ComparisonContext) GetParser() antlr.Parser { return s.parser }

func (s *ComparisonContext) AllTerme() []ITermeContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(ITermeContext); ok {
			len++
		}
	}

	tst := make([]ITermeContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(ITermeContext); ok {
			tst[i] = t.(ITermeContext)
			i++
		}
	}

	return tst
}

func (s *ComparisonContext) Terme(i int) ITermeContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ITermeContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(ITermeContext)
}

func (s *ComparisonContext) AllLT() []antlr.TerminalNode {
	return s.GetTokens(MinisoftParserLT)
}

func (s *ComparisonContext) LT(i int) antlr.TerminalNode {
	return s.GetToken(MinisoftParserLT, i)
}

func (s *ComparisonContext) AllGT() []antlr.TerminalNode {
	return s.GetTokens(MinisoftParserGT)
}

func (s *ComparisonContext) GT(i int) antlr.TerminalNode {
	return s.GetToken(MinisoftParserGT, i)
}

func (s *ComparisonContext) AllLTE() []antlr.TerminalNode {
	return s.GetTokens(MinisoftParserLTE)
}

func (s *ComparisonContext) LTE(i int) antlr.TerminalNode {
	return s.GetToken(MinisoftParserLTE, i)
}

func (s *ComparisonContext) AllGTE() []antlr.TerminalNode {
	return s.GetTokens(MinisoftParserGTE)
}

func (s *ComparisonContext) GTE(i int) antlr.TerminalNode {
	return s.GetToken(MinisoftParserGTE, i)
}

func (s *ComparisonContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ComparisonContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *ComparisonContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(MinisoftParserListener); ok {
		listenerT.EnterComparison(s)
	}
}

func (s *ComparisonContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(MinisoftParserListener); ok {
		listenerT.ExitComparison(s)
	}
}

func (p *MinisoftParser) Comparison() (localctx IComparisonContext) {
	localctx = NewComparisonContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 26, MinisoftParserRULE_comparison)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(161)
		p.Terme()
	}
	p.SetState(166)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	for (int64(_la) & ^0x3f) == 0 && ((int64(1)<<_la)&4026531840) != 0 {
		{
			p.SetState(162)
			_la = p.GetTokenStream().LA(1)

			if !((int64(_la) & ^0x3f) == 0 && ((int64(1)<<_la)&4026531840) != 0) {
				p.GetErrorHandler().RecoverInline(p)
			} else {
				p.GetErrorHandler().ReportMatch(p)
				p.Consume()
			}
		}
		{
			p.SetState(163)
			p.Terme()
		}

		p.SetState(168)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// ITermeContext is an interface to support dynamic dispatch.
type ITermeContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	AllFacteur() []IFacteurContext
	Facteur(i int) IFacteurContext
	AllPLUS() []antlr.TerminalNode
	PLUS(i int) antlr.TerminalNode
	AllMINUS() []antlr.TerminalNode
	MINUS(i int) antlr.TerminalNode

	// IsTermeContext differentiates from other interfaces.
	IsTermeContext()
}

type TermeContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyTermeContext() *TermeContext {
	var p = new(TermeContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = MinisoftParserRULE_terme
	return p
}

func InitEmptyTermeContext(p *TermeContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = MinisoftParserRULE_terme
}

func (*TermeContext) IsTermeContext() {}

func NewTermeContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *TermeContext {
	var p = new(TermeContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = MinisoftParserRULE_terme

	return p
}

func (s *TermeContext) GetParser() antlr.Parser { return s.parser }

func (s *TermeContext) AllFacteur() []IFacteurContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IFacteurContext); ok {
			len++
		}
	}

	tst := make([]IFacteurContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IFacteurContext); ok {
			tst[i] = t.(IFacteurContext)
			i++
		}
	}

	return tst
}

func (s *TermeContext) Facteur(i int) IFacteurContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IFacteurContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IFacteurContext)
}

func (s *TermeContext) AllPLUS() []antlr.TerminalNode {
	return s.GetTokens(MinisoftParserPLUS)
}

func (s *TermeContext) PLUS(i int) antlr.TerminalNode {
	return s.GetToken(MinisoftParserPLUS, i)
}

func (s *TermeContext) AllMINUS() []antlr.TerminalNode {
	return s.GetTokens(MinisoftParserMINUS)
}

func (s *TermeContext) MINUS(i int) antlr.TerminalNode {
	return s.GetToken(MinisoftParserMINUS, i)
}

func (s *TermeContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *TermeContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *TermeContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(MinisoftParserListener); ok {
		listenerT.EnterTerme(s)
	}
}

func (s *TermeContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(MinisoftParserListener); ok {
		listenerT.ExitTerme(s)
	}
}

func (p *MinisoftParser) Terme() (localctx ITermeContext) {
	localctx = NewTermeContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 28, MinisoftParserRULE_terme)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(169)
		p.Facteur()
	}
	p.SetState(174)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	for _la == MinisoftParserPLUS || _la == MinisoftParserMINUS {
		{
			p.SetState(170)
			_la = p.GetTokenStream().LA(1)

			if !(_la == MinisoftParserPLUS || _la == MinisoftParserMINUS) {
				p.GetErrorHandler().RecoverInline(p)
			} else {
				p.GetErrorHandler().ReportMatch(p)
				p.Consume()
			}
		}
		{
			p.SetState(171)
			p.Facteur()
		}

		p.SetState(176)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IFacteurContext is an interface to support dynamic dispatch.
type IFacteurContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	AllPrimary() []IPrimaryContext
	Primary(i int) IPrimaryContext
	AllMULT() []antlr.TerminalNode
	MULT(i int) antlr.TerminalNode
	AllDIV() []antlr.TerminalNode
	DIV(i int) antlr.TerminalNode

	// IsFacteurContext differentiates from other interfaces.
	IsFacteurContext()
}

type FacteurContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyFacteurContext() *FacteurContext {
	var p = new(FacteurContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = MinisoftParserRULE_facteur
	return p
}

func InitEmptyFacteurContext(p *FacteurContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = MinisoftParserRULE_facteur
}

func (*FacteurContext) IsFacteurContext() {}

func NewFacteurContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *FacteurContext {
	var p = new(FacteurContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = MinisoftParserRULE_facteur

	return p
}

func (s *FacteurContext) GetParser() antlr.Parser { return s.parser }

func (s *FacteurContext) AllPrimary() []IPrimaryContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IPrimaryContext); ok {
			len++
		}
	}

	tst := make([]IPrimaryContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IPrimaryContext); ok {
			tst[i] = t.(IPrimaryContext)
			i++
		}
	}

	return tst
}

func (s *FacteurContext) Primary(i int) IPrimaryContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IPrimaryContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IPrimaryContext)
}

func (s *FacteurContext) AllMULT() []antlr.TerminalNode {
	return s.GetTokens(MinisoftParserMULT)
}

func (s *FacteurContext) MULT(i int) antlr.TerminalNode {
	return s.GetToken(MinisoftParserMULT, i)
}

func (s *FacteurContext) AllDIV() []antlr.TerminalNode {
	return s.GetTokens(MinisoftParserDIV)
}

func (s *FacteurContext) DIV(i int) antlr.TerminalNode {
	return s.GetToken(MinisoftParserDIV, i)
}

func (s *FacteurContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *FacteurContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *FacteurContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(MinisoftParserListener); ok {
		listenerT.EnterFacteur(s)
	}
}

func (s *FacteurContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(MinisoftParserListener); ok {
		listenerT.ExitFacteur(s)
	}
}

func (p *MinisoftParser) Facteur() (localctx IFacteurContext) {
	localctx = NewFacteurContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 30, MinisoftParserRULE_facteur)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(177)
		p.Primary()
	}
	p.SetState(182)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	for _la == MinisoftParserMULT || _la == MinisoftParserDIV {
		{
			p.SetState(178)
			_la = p.GetTokenStream().LA(1)

			if !(_la == MinisoftParserMULT || _la == MinisoftParserDIV) {
				p.GetErrorHandler().RecoverInline(p)
			} else {
				p.GetErrorHandler().ReportMatch(p)
				p.Consume()
			}
		}
		{
			p.SetState(179)
			p.Primary()
		}

		p.SetState(184)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IPrimaryContext is an interface to support dynamic dispatch.
type IPrimaryContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	ENTIER() antlr.TerminalNode
	REEL() antlr.TerminalNode
	ENTIER_S() antlr.TerminalNode
	REEL_S() antlr.TerminalNode
	ID() antlr.TerminalNode
	LBRACK() antlr.TerminalNode
	Expression() IExpressionContext
	RBRACK() antlr.TerminalNode
	LPAREN() antlr.TerminalNode
	RPAREN() antlr.TerminalNode
	NOT() antlr.TerminalNode

	// IsPrimaryContext differentiates from other interfaces.
	IsPrimaryContext()
}

type PrimaryContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyPrimaryContext() *PrimaryContext {
	var p = new(PrimaryContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = MinisoftParserRULE_primary
	return p
}

func InitEmptyPrimaryContext(p *PrimaryContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = MinisoftParserRULE_primary
}

func (*PrimaryContext) IsPrimaryContext() {}

func NewPrimaryContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *PrimaryContext {
	var p = new(PrimaryContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = MinisoftParserRULE_primary

	return p
}

func (s *PrimaryContext) GetParser() antlr.Parser { return s.parser }

func (s *PrimaryContext) ENTIER() antlr.TerminalNode {
	return s.GetToken(MinisoftParserENTIER, 0)
}

func (s *PrimaryContext) REEL() antlr.TerminalNode {
	return s.GetToken(MinisoftParserREEL, 0)
}

func (s *PrimaryContext) ENTIER_S() antlr.TerminalNode {
	return s.GetToken(MinisoftParserENTIER_S, 0)
}

func (s *PrimaryContext) REEL_S() antlr.TerminalNode {
	return s.GetToken(MinisoftParserREEL_S, 0)
}

func (s *PrimaryContext) ID() antlr.TerminalNode {
	return s.GetToken(MinisoftParserID, 0)
}

func (s *PrimaryContext) LBRACK() antlr.TerminalNode {
	return s.GetToken(MinisoftParserLBRACK, 0)
}

func (s *PrimaryContext) Expression() IExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *PrimaryContext) RBRACK() antlr.TerminalNode {
	return s.GetToken(MinisoftParserRBRACK, 0)
}

func (s *PrimaryContext) LPAREN() antlr.TerminalNode {
	return s.GetToken(MinisoftParserLPAREN, 0)
}

func (s *PrimaryContext) RPAREN() antlr.TerminalNode {
	return s.GetToken(MinisoftParserRPAREN, 0)
}

func (s *PrimaryContext) NOT() antlr.TerminalNode {
	return s.GetToken(MinisoftParserNOT, 0)
}

func (s *PrimaryContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *PrimaryContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *PrimaryContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(MinisoftParserListener); ok {
		listenerT.EnterPrimary(s)
	}
}

func (s *PrimaryContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(MinisoftParserListener); ok {
		listenerT.ExitPrimary(s)
	}
}

func (p *MinisoftParser) Primary() (localctx IPrimaryContext) {
	localctx = NewPrimaryContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 32, MinisoftParserRULE_primary)
	p.SetState(204)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}

	switch p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 12, p.GetParserRuleContext()) {
	case 1:
		p.EnterOuterAlt(localctx, 1)
		{
			p.SetState(185)
			p.Match(MinisoftParserENTIER)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case 2:
		p.EnterOuterAlt(localctx, 2)
		{
			p.SetState(186)
			p.Match(MinisoftParserREEL)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case 3:
		p.EnterOuterAlt(localctx, 3)
		{
			p.SetState(187)
			p.Match(MinisoftParserENTIER_S)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case 4:
		p.EnterOuterAlt(localctx, 4)
		{
			p.SetState(188)
			p.Match(MinisoftParserREEL_S)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case 5:
		p.EnterOuterAlt(localctx, 5)
		{
			p.SetState(189)
			p.Match(MinisoftParserID)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case 6:
		p.EnterOuterAlt(localctx, 6)
		{
			p.SetState(190)
			p.Match(MinisoftParserID)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(191)
			p.Match(MinisoftParserLBRACK)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(192)
			p.Expression()
		}
		{
			p.SetState(193)
			p.Match(MinisoftParserRBRACK)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case 7:
		p.EnterOuterAlt(localctx, 7)
		{
			p.SetState(195)
			p.Match(MinisoftParserLPAREN)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(196)
			p.Expression()
		}
		{
			p.SetState(197)
			p.Match(MinisoftParserRPAREN)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case 8:
		p.EnterOuterAlt(localctx, 8)
		{
			p.SetState(199)
			p.Match(MinisoftParserNOT)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(200)
			p.Match(MinisoftParserLPAREN)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(201)
			p.Expression()
		}
		{
			p.SetState(202)
			p.Match(MinisoftParserRPAREN)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case antlr.ATNInvalidAltNumber:
		goto errorExit
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IConditionContext is an interface to support dynamic dispatch.
type IConditionContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	IF() antlr.TerminalNode
	LPAREN() antlr.TerminalNode
	Expression() IExpressionContext
	RPAREN() antlr.TerminalNode
	THEN() antlr.TerminalNode
	AllBlock() []IBlockContext
	Block(i int) IBlockContext
	ELSE() antlr.TerminalNode

	// IsConditionContext differentiates from other interfaces.
	IsConditionContext()
}

type ConditionContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyConditionContext() *ConditionContext {
	var p = new(ConditionContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = MinisoftParserRULE_condition
	return p
}

func InitEmptyConditionContext(p *ConditionContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = MinisoftParserRULE_condition
}

func (*ConditionContext) IsConditionContext() {}

func NewConditionContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *ConditionContext {
	var p = new(ConditionContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = MinisoftParserRULE_condition

	return p
}

func (s *ConditionContext) GetParser() antlr.Parser { return s.parser }

func (s *ConditionContext) IF() antlr.TerminalNode {
	return s.GetToken(MinisoftParserIF, 0)
}

func (s *ConditionContext) LPAREN() antlr.TerminalNode {
	return s.GetToken(MinisoftParserLPAREN, 0)
}

func (s *ConditionContext) Expression() IExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *ConditionContext) RPAREN() antlr.TerminalNode {
	return s.GetToken(MinisoftParserRPAREN, 0)
}

func (s *ConditionContext) THEN() antlr.TerminalNode {
	return s.GetToken(MinisoftParserTHEN, 0)
}

func (s *ConditionContext) AllBlock() []IBlockContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IBlockContext); ok {
			len++
		}
	}

	tst := make([]IBlockContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IBlockContext); ok {
			tst[i] = t.(IBlockContext)
			i++
		}
	}

	return tst
}

func (s *ConditionContext) Block(i int) IBlockContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IBlockContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IBlockContext)
}

func (s *ConditionContext) ELSE() antlr.TerminalNode {
	return s.GetToken(MinisoftParserELSE, 0)
}

func (s *ConditionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ConditionContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *ConditionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(MinisoftParserListener); ok {
		listenerT.EnterCondition(s)
	}
}

func (s *ConditionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(MinisoftParserListener); ok {
		listenerT.ExitCondition(s)
	}
}

func (p *MinisoftParser) Condition() (localctx IConditionContext) {
	localctx = NewConditionContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 34, MinisoftParserRULE_condition)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(206)
		p.Match(MinisoftParserIF)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(207)
		p.Match(MinisoftParserLPAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(208)
		p.Expression()
	}
	{
		p.SetState(209)
		p.Match(MinisoftParserRPAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(210)
		p.Match(MinisoftParserTHEN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(211)
		p.Block()
	}
	p.SetState(214)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	if _la == MinisoftParserELSE {
		{
			p.SetState(212)
			p.Match(MinisoftParserELSE)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(213)
			p.Block()
		}

	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IBoucleDoContext is an interface to support dynamic dispatch.
type IBoucleDoContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	DO() antlr.TerminalNode
	Block() IBlockContext
	WHILE() antlr.TerminalNode
	LPAREN() antlr.TerminalNode
	Expression() IExpressionContext
	RPAREN() antlr.TerminalNode

	// IsBoucleDoContext differentiates from other interfaces.
	IsBoucleDoContext()
}

type BoucleDoContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyBoucleDoContext() *BoucleDoContext {
	var p = new(BoucleDoContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = MinisoftParserRULE_boucleDo
	return p
}

func InitEmptyBoucleDoContext(p *BoucleDoContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = MinisoftParserRULE_boucleDo
}

func (*BoucleDoContext) IsBoucleDoContext() {}

func NewBoucleDoContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *BoucleDoContext {
	var p = new(BoucleDoContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = MinisoftParserRULE_boucleDo

	return p
}

func (s *BoucleDoContext) GetParser() antlr.Parser { return s.parser }

func (s *BoucleDoContext) DO() antlr.TerminalNode {
	return s.GetToken(MinisoftParserDO, 0)
}

func (s *BoucleDoContext) Block() IBlockContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IBlockContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IBlockContext)
}

func (s *BoucleDoContext) WHILE() antlr.TerminalNode {
	return s.GetToken(MinisoftParserWHILE, 0)
}

func (s *BoucleDoContext) LPAREN() antlr.TerminalNode {
	return s.GetToken(MinisoftParserLPAREN, 0)
}

func (s *BoucleDoContext) Expression() IExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *BoucleDoContext) RPAREN() antlr.TerminalNode {
	return s.GetToken(MinisoftParserRPAREN, 0)
}

func (s *BoucleDoContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *BoucleDoContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *BoucleDoContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(MinisoftParserListener); ok {
		listenerT.EnterBoucleDo(s)
	}
}

func (s *BoucleDoContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(MinisoftParserListener); ok {
		listenerT.ExitBoucleDo(s)
	}
}

func (p *MinisoftParser) BoucleDo() (localctx IBoucleDoContext) {
	localctx = NewBoucleDoContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 36, MinisoftParserRULE_boucleDo)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(216)
		p.Match(MinisoftParserDO)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(217)
		p.Block()
	}
	{
		p.SetState(218)
		p.Match(MinisoftParserWHILE)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(219)
		p.Match(MinisoftParserLPAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(220)
		p.Expression()
	}
	{
		p.SetState(221)
		p.Match(MinisoftParserRPAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IBoucleForContext is an interface to support dynamic dispatch.
type IBoucleForContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	FOR() antlr.TerminalNode
	ID() antlr.TerminalNode
	FROM() antlr.TerminalNode
	AllExpression() []IExpressionContext
	Expression(i int) IExpressionContext
	TO() antlr.TerminalNode
	DO() antlr.TerminalNode
	Block() IBlockContext
	STEP() antlr.TerminalNode
	SEMICOLON() antlr.TerminalNode

	// IsBoucleForContext differentiates from other interfaces.
	IsBoucleForContext()
}

type BoucleForContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyBoucleForContext() *BoucleForContext {
	var p = new(BoucleForContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = MinisoftParserRULE_boucleFor
	return p
}

func InitEmptyBoucleForContext(p *BoucleForContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = MinisoftParserRULE_boucleFor
}

func (*BoucleForContext) IsBoucleForContext() {}

func NewBoucleForContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *BoucleForContext {
	var p = new(BoucleForContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = MinisoftParserRULE_boucleFor

	return p
}

func (s *BoucleForContext) GetParser() antlr.Parser { return s.parser }

func (s *BoucleForContext) FOR() antlr.TerminalNode {
	return s.GetToken(MinisoftParserFOR, 0)
}

func (s *BoucleForContext) ID() antlr.TerminalNode {
	return s.GetToken(MinisoftParserID, 0)
}

func (s *BoucleForContext) FROM() antlr.TerminalNode {
	return s.GetToken(MinisoftParserFROM, 0)
}

func (s *BoucleForContext) AllExpression() []IExpressionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IExpressionContext); ok {
			len++
		}
	}

	tst := make([]IExpressionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IExpressionContext); ok {
			tst[i] = t.(IExpressionContext)
			i++
		}
	}

	return tst
}

func (s *BoucleForContext) Expression(i int) IExpressionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *BoucleForContext) TO() antlr.TerminalNode {
	return s.GetToken(MinisoftParserTO, 0)
}

func (s *BoucleForContext) DO() antlr.TerminalNode {
	return s.GetToken(MinisoftParserDO, 0)
}

func (s *BoucleForContext) Block() IBlockContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IBlockContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IBlockContext)
}

func (s *BoucleForContext) STEP() antlr.TerminalNode {
	return s.GetToken(MinisoftParserSTEP, 0)
}

func (s *BoucleForContext) SEMICOLON() antlr.TerminalNode {
	return s.GetToken(MinisoftParserSEMICOLON, 0)
}

func (s *BoucleForContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *BoucleForContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *BoucleForContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(MinisoftParserListener); ok {
		listenerT.EnterBoucleFor(s)
	}
}

func (s *BoucleForContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(MinisoftParserListener); ok {
		listenerT.ExitBoucleFor(s)
	}
}

func (p *MinisoftParser) BoucleFor() (localctx IBoucleForContext) {
	localctx = NewBoucleForContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 38, MinisoftParserRULE_boucleFor)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(223)
		p.Match(MinisoftParserFOR)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(224)
		p.Match(MinisoftParserID)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(225)
		p.Match(MinisoftParserFROM)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(226)
		p.Expression()
	}
	{
		p.SetState(227)
		p.Match(MinisoftParserTO)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(228)
		p.Expression()
	}
	p.SetState(231)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	if _la == MinisoftParserSTEP {
		{
			p.SetState(229)
			p.Match(MinisoftParserSTEP)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(230)
			p.Expression()
		}

	}
	{
		p.SetState(233)
		p.Match(MinisoftParserDO)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(234)
		p.Block()
	}
	p.SetState(236)
	p.GetErrorHandler().Sync(p)

	if p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 15, p.GetParserRuleContext()) == 1 {
		{
			p.SetState(235)
			p.Match(MinisoftParserSEMICOLON)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	} else if p.HasError() { // JIM
		goto errorExit
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// ILectureContext is an interface to support dynamic dispatch.
type ILectureContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	INPUT() antlr.TerminalNode
	LPAREN() antlr.TerminalNode
	ID() antlr.TerminalNode
	RPAREN() antlr.TerminalNode
	LBRACK() antlr.TerminalNode
	Expression() IExpressionContext
	RBRACK() antlr.TerminalNode

	// IsLectureContext differentiates from other interfaces.
	IsLectureContext()
}

type LectureContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyLectureContext() *LectureContext {
	var p = new(LectureContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = MinisoftParserRULE_lecture
	return p
}

func InitEmptyLectureContext(p *LectureContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = MinisoftParserRULE_lecture
}

func (*LectureContext) IsLectureContext() {}

func NewLectureContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *LectureContext {
	var p = new(LectureContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = MinisoftParserRULE_lecture

	return p
}

func (s *LectureContext) GetParser() antlr.Parser { return s.parser }

func (s *LectureContext) INPUT() antlr.TerminalNode {
	return s.GetToken(MinisoftParserINPUT, 0)
}

func (s *LectureContext) LPAREN() antlr.TerminalNode {
	return s.GetToken(MinisoftParserLPAREN, 0)
}

func (s *LectureContext) ID() antlr.TerminalNode {
	return s.GetToken(MinisoftParserID, 0)
}

func (s *LectureContext) RPAREN() antlr.TerminalNode {
	return s.GetToken(MinisoftParserRPAREN, 0)
}

func (s *LectureContext) LBRACK() antlr.TerminalNode {
	return s.GetToken(MinisoftParserLBRACK, 0)
}

func (s *LectureContext) Expression() IExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *LectureContext) RBRACK() antlr.TerminalNode {
	return s.GetToken(MinisoftParserRBRACK, 0)
}

func (s *LectureContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *LectureContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *LectureContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(MinisoftParserListener); ok {
		listenerT.EnterLecture(s)
	}
}

func (s *LectureContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(MinisoftParserListener); ok {
		listenerT.ExitLecture(s)
	}
}

func (p *MinisoftParser) Lecture() (localctx ILectureContext) {
	localctx = NewLectureContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 40, MinisoftParserRULE_lecture)
	p.SetState(250)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}

	switch p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 16, p.GetParserRuleContext()) {
	case 1:
		p.EnterOuterAlt(localctx, 1)
		{
			p.SetState(238)
			p.Match(MinisoftParserINPUT)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(239)
			p.Match(MinisoftParserLPAREN)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(240)
			p.Match(MinisoftParserID)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(241)
			p.Match(MinisoftParserRPAREN)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case 2:
		p.EnterOuterAlt(localctx, 2)
		{
			p.SetState(242)
			p.Match(MinisoftParserINPUT)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(243)
			p.Match(MinisoftParserLPAREN)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(244)
			p.Match(MinisoftParserID)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(245)
			p.Match(MinisoftParserLBRACK)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(246)
			p.Expression()
		}
		{
			p.SetState(247)
			p.Match(MinisoftParserRBRACK)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(248)
			p.Match(MinisoftParserRPAREN)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case antlr.ATNInvalidAltNumber:
		goto errorExit
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IEcritureContext is an interface to support dynamic dispatch.
type IEcritureContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	OUTPUT() antlr.TerminalNode
	LPAREN() antlr.TerminalNode
	RPAREN() antlr.TerminalNode
	STRING() antlr.TerminalNode
	AllExpression() []IExpressionContext
	Expression(i int) IExpressionContext
	AllCOMMA() []antlr.TerminalNode
	COMMA(i int) antlr.TerminalNode

	// IsEcritureContext differentiates from other interfaces.
	IsEcritureContext()
}

type EcritureContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyEcritureContext() *EcritureContext {
	var p = new(EcritureContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = MinisoftParserRULE_ecriture
	return p
}

func InitEmptyEcritureContext(p *EcritureContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = MinisoftParserRULE_ecriture
}

func (*EcritureContext) IsEcritureContext() {}

func NewEcritureContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *EcritureContext {
	var p = new(EcritureContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = MinisoftParserRULE_ecriture

	return p
}

func (s *EcritureContext) GetParser() antlr.Parser { return s.parser }

func (s *EcritureContext) OUTPUT() antlr.TerminalNode {
	return s.GetToken(MinisoftParserOUTPUT, 0)
}

func (s *EcritureContext) LPAREN() antlr.TerminalNode {
	return s.GetToken(MinisoftParserLPAREN, 0)
}

func (s *EcritureContext) RPAREN() antlr.TerminalNode {
	return s.GetToken(MinisoftParserRPAREN, 0)
}

func (s *EcritureContext) STRING() antlr.TerminalNode {
	return s.GetToken(MinisoftParserSTRING, 0)
}

func (s *EcritureContext) AllExpression() []IExpressionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IExpressionContext); ok {
			len++
		}
	}

	tst := make([]IExpressionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IExpressionContext); ok {
			tst[i] = t.(IExpressionContext)
			i++
		}
	}

	return tst
}

func (s *EcritureContext) Expression(i int) IExpressionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *EcritureContext) AllCOMMA() []antlr.TerminalNode {
	return s.GetTokens(MinisoftParserCOMMA)
}

func (s *EcritureContext) COMMA(i int) antlr.TerminalNode {
	return s.GetToken(MinisoftParserCOMMA, i)
}

func (s *EcritureContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *EcritureContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *EcritureContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(MinisoftParserListener); ok {
		listenerT.EnterEcriture(s)
	}
}

func (s *EcritureContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(MinisoftParserListener); ok {
		listenerT.ExitEcriture(s)
	}
}

func (p *MinisoftParser) Ecriture() (localctx IEcritureContext) {
	localctx = NewEcritureContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 42, MinisoftParserRULE_ecriture)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(252)
		p.Match(MinisoftParserOUTPUT)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(253)
		p.Match(MinisoftParserLPAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	p.SetState(263)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}

	switch p.GetTokenStream().LA(1) {
	case MinisoftParserSTRING:
		{
			p.SetState(254)
			p.Match(MinisoftParserSTRING)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		p.SetState(259)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)

		for _la == MinisoftParserCOMMA {
			{
				p.SetState(255)
				p.Match(MinisoftParserCOMMA)
				if p.HasError() {
					// Recognition error - abort rule
					goto errorExit
				}
			}
			{
				p.SetState(256)
				p.Expression()
			}

			p.SetState(261)
			p.GetErrorHandler().Sync(p)
			if p.HasError() {
				goto errorExit
			}
			_la = p.GetTokenStream().LA(1)
		}

	case MinisoftParserNOT, MinisoftParserLPAREN, MinisoftParserID, MinisoftParserENTIER_S, MinisoftParserREEL_S, MinisoftParserENTIER, MinisoftParserREEL:
		{
			p.SetState(262)
			p.Expression()
		}

	default:
		p.SetError(antlr.NewNoViableAltException(p, nil, nil, nil, nil, nil))
		goto errorExit
	}
	{
		p.SetState(265)
		p.Match(MinisoftParserRPAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}
