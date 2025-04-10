# Minisoft Compiler Documentation

## Table of Contents

- [Overview](#overview)
- [Project Structure](#project-structure)
- [Grammar Definition](#grammar-definition)
- [Parsing Process](#parsing-process)
- [Abstract Syntax Tree (AST)](#abstract-syntax-tree-ast)
- [Code Generation](#code-generation)
- [Main Execution Flow](#main-execution-flow)
- [Functions and Components Reference](#functions-and-components-reference)

## Overview

The Minisoft compiler is a tool that translates source code written in the Minisoft language (with `.ms` file extension) into C code, which can then be compiled into executable programs. This compiler follows a typical compiler pipeline:

1. **Lexical Analysis**: Converts source code into tokens
2. **Syntax Analysis**: Parses tokens into a parse tree
3. **AST Construction**: Builds an abstract syntax tree from the parse tree
4. **Code Generation**: Converts the AST into C code

The compiler is implemented in Go and uses ANTLR4 for lexical and syntax analysis.

## Project Structure

The project is organized into several key directories and files:

- `grammar/`: Contains ANTLR4 grammar definitions
- `MinisoftLexer.g4`: Defines lexical tokens
- `MinisoftParser.g4`: Defines syntax rules
- `parser/`: Contains code for parsing and AST construction
- `parser.go`: Main parsing functionality
- `visitor.go`: Visitor implementation for AST construction
- `ast/`: Contains Abstract Syntax Tree definitions
- `ast.go`: Defines AST node types and structures
- `main.go`: Entry point of the compiler
- `build/`: Contains example output files

## Grammar Definition

### Lexer Grammar (MinisoftLexer.g4)

The lexer grammar defines the tokens used in the Minisoft language, including:

- Keywords: `FUNCTION`, `IF`, `ELSE`, `WHILE`, `RETURN`, etc.
- Operators: `PLUS`, `MINUS`, `MUL`, `DIV`, etc.
- Literals: `INT_LITERAL`, `FLOAT_LITERAL`, `STRING_LITERAL`, etc.
- Identifiers: `IDENTIFIER`
- Comments and whitespace

### Parser Grammar (MinisoftParser.g4)

The parser grammar defines the syntax rules of the Minisoft language, including:

- Program structure
- Function definitions
- Variable declarations
- Statements (if, while, return, etc.)
- Expressions (arithmetic, logical, etc.)
- Type system

## Parsing Process

The parsing process is implemented in `parser/parser.go` and involves:

1. **Lexical Analysis**: The source code is tokenized using the ANTLR4 lexer.
2. **Syntax Analysis**: The tokens are parsed using the ANTLR4 parser to create a parse tree.
3. **AST Construction**: A visitor pattern is used to traverse the parse tree and construct an AST.

Key functions in the parsing process:

- `Parse()`: Main parsing function that processes input files
- `visitXXX()` methods: Various visitor methods for different syntax rules

## Abstract Syntax Tree (AST)

The AST is defined in `ast/ast.go` and represents the hierarchical structure of the code. The AST nodes include:

- `Program`: Represents the entire program
- `FunctionDecl`: Represents function declarations
- `VarDecl`: Represents variable declarations
- `BlockStmt`: Represents blocks of statements
- `IfStmt`, `WhileStmt`, `ReturnStmt`: Various statement types
- `BinaryExpr`, `UnaryExpr`, `CallExpr`: Various expression types

Each AST node typically includes:
- Node type information
- Children nodes
- Position information (line, column)
- Type information

## Code Generation

The code generation process converts the AST into equivalent C code. This involves:

1. Traversing the AST
2. Converting each node to corresponding C code
3. Handling type conversions and runtime support

The primary function is `Generate()` which transforms the AST into C source code.

## Main Execution Flow

The main execution flow of the compiler is defined in `main.go`:

1. Parse command-line arguments
2. Read source files
3. Parse source files into ASTs
4. Perform semantic analysis and type checking
5. Generate C code
6. Write output files

## Functions and Components Reference

This section provides a detailed reference for all significant functions in the compiler, organized by file.

### main.go

The main file serves as the entry point of the compiler and orchestrates the overall compilation process:

- `main()`: Entry point of the compiler. Parses command-line arguments and initiates the compilation pipeline.
- `compileFile(inputPath string, outputPath string) error`: Processes a single source file, coordinating parsing, AST construction, and code generation.
- `loadSourceFile(filePath string) (string, error)`: Reads the content of a source file into memory.
- `writeOutputFile(filePath string, content string) error`: Writes generated C code to an output file.
- `getOutputPath(inputPath string) string`: Derives the output file path from the input file path, typically by replacing .ms with .ms.c.
- `printError(err error, filename string, line, column int)`: Formats and prints compilation errors with source location information.

### parser/parser.go

This file handles the parsing process, converting source code into an AST:

- `Parse(filename string, source string) (*ast.Program, error)`: Main entry point for parsing. Takes source code as input and returns an AST.
- Parameters: filename (for error reporting), source code string
- Returns: Abstract Syntax Tree representation or error
- Interaction: Calls ANTLR4 to perform lexical and syntax analysis, then uses the visitor to build the AST
- `NewErrorListener(filename string) *ErrorListener`: Creates a custom error listener for ANTLR4.
- `SyntaxError(recognizer antlr.Recognizer, offendingSymbol interface{}, line, column int, msg string, e antlr.RecognitionException)`: Custom error handling for syntax errors.
- `ReportAmbiguity(...)`, `ReportAttemptingFullContext(...)`, `ReportContextSensitivity(...)`: Additional error reporting functions required by the ANTLR4 interface.

### parser/visitor.go

The visitor implementation traverses the parse tree and constructs an AST:

- `NewParseTreeVisitor() *ParseTreeVisitor`: Creates a new visitor for traversing the parse tree.
- `Visit(tree antlr.ParseTree) interface{}`: Entry point for the visitor pattern.
- `visitProgram(ctx *parser.ProgramContext) *ast.Program`: Constructs the root AST node.
- Parameters: Program context from ANTLR4 parser
- Returns: Program AST node containing all declarations
- Interaction: Calls other visitor methods to process function declarations and other top-level constructs
- `visitFunctionDecl(ctx *parser.FunctionDeclContext) *ast.FunctionDecl`: Processes function declarations.
- Parameters: Function declaration context
- Returns: Function declaration AST node
- Interaction: Calls visitParams(), visitType(), and visitBlock() to process function components
- `visitVarDecl(ctx *parser.VarDeclContext) *ast.VarDecl`: Processes variable declarations.
- `visitParameter(ctx *parser.ParameterContext) *ast.Parameter`: Processes function parameters.
- `visitType(ctx *parser.TypeContext) ast.Type`: Processes type specifications.
- `visitBlock(ctx *parser.BlockContext) *ast.BlockStmt`: Processes block statements (sequences of statements).
- `visitStatement(ctx *parser.StatementContext) ast.Stmt`: Generic method for processing statements.
- `visitIfStmt(ctx *parser.IfStmtContext) *ast.IfStmt`: Processes if statements.
- `visitWhileStmt(ctx *parser.WhileStmtContext) *ast.WhileStmt`: Processes while loops.
- `visitReturnStmt(ctx *parser.ReturnStmtContext) *ast.ReturnStmt`: Processes return statements.
- `visitExpressionStmt(ctx *parser.ExpressionStmtContext) *ast.ExprStmt`: Processes expression statements.
- `visitExpression(ctx *parser.ExpressionContext) ast.Expr`: Generic method for processing expressions.
- `visitAssignExpr(ctx *parser.AssignExprContext) *ast.AssignExpr`: Processes assignment expressions.
- `visitLogicalExpr(ctx *parser.LogicalExprContext) *ast.BinaryExpr`: Processes logical expressions.
- `visitComparisonExpr(ctx *parser.ComparisonExprContext) *ast.BinaryExpr`: Processes comparison expressions.
- `visitAdditiveExpr(ctx *parser.AdditiveExprContext) *ast.BinaryExpr`: Processes addition and subtraction.
- `visitMultiplicativeExpr(ctx *parser.MultiplicativeExprContext) *ast.BinaryExpr`: Processes multiplication and division.
- `visitUnaryExpr(ctx *parser.UnaryExprContext) *ast.UnaryExpr`: Processes unary operations.
- `visitPrimaryExpr(ctx *parser.PrimaryExprContext) ast.Expr`: Processes primary expressions (literals, identifiers, etc.).
- `visitLiteral(ctx *parser.LiteralContext) ast.Expr`: Processes literal values.
- `visitIdentifier(ctx *parser.IdentifierContext) *ast.Identifier`: Processes identifiers.
- `visitCallExpr(ctx *parser.CallExprContext) *ast.CallExpr`: Processes function calls.
- `visitExpressionList(ctx *parser.ExpressionListContext) []ast.Expr`: Processes lists of expressions.

### ast/ast.go

Defines the Abstract Syntax Tree structure used to represent the program:

- `Node` interface: Base interface for all AST nodes with common methods:
- `Pos() Position`: Returns the position of the node in the source code.
- `Type() Type`: Returns the type of the node.
- `Position` struct: Stores source code location information (line, column).
- `Program` struct: Represents the entire program.
- Fields: declarations (list of top-level declarations)
- Methods: Node interface implementation
- `Decl` interface: Interface for declarations (functions, variables).
- `FunctionDecl` struct: Represents function declarations.
- Fields: name, parameters, return type, body
- Methods: Node and Decl interface implementations
- `VarDecl` struct: Represents variable declarations.
- Fields: name, type, initializer
- Methods: Node and Decl interface implementations
- `Parameter` struct: Represents function parameters.
- Fields: name, type
- Methods: Node interface implementation
- `Stmt` interface: Interface for statements.
- `BlockStmt`, `IfStmt`, `WhileStmt`, `ReturnStmt`, `ExprStmt`: Various statement types.
- Each implements the Stmt interface with specific fields and methods
- `Expr` interface: Interface for expressions.
- `BinaryExpr` struct: Represents binary operations.
- Fields: left operand, operator, right operand
- Methods: Node and Expr interface implementations
- `UnaryExpr` struct: Represents unary operations.
- Fields: operator, operand
- Methods: Node and Expr interface implementations
- `CallExpr` struct: Represents function calls.
- Fields: function name, arguments
- Methods: Node and Expr interface implementations
- `Identifier` struct: Represents identifiers.
- Fields: name
- Methods: Node and Expr interface implementations
- `IntLiteral`, `FloatLiteral`, `StringLiteral`, `BoolLiteral`: Various literal types.
- Each implements the Expr interface with specific fields and methods
- `Type` interface: Interface for type information.
- `BasicType`, `ArrayType`, `FunctionType`: Various type implementations.
- Each implements the Type interface with specific fields and methods

### Code Generation Module (codegen/codegen.go)

This module transforms the AST into C code:

- `Generate(program *ast.Program) string`: Main entry point for code generation.
- Parameters: Program AST
- Returns: Generated C code as string
- Interaction: Traverses the AST and calls specific generation methods for each node type
- `GenerateFunction(function *ast.FunctionDecl) string`: Generates C code for function declarations.
- `GenerateStatement(stmt ast.Stmt) string`: Generates C code for statements.
- `GenerateExpression(expr ast.Expr) string`: Generates C code for expressions.
- `GenerateType(type ast.Type) string`: Converts Minisoft types to C types.
- `GenerateBuiltins() string`: Generates code for built-in functions and runtime support.
- `GenerateVarDeclaration(varDecl *ast.VarDecl) string`: Generates code for variable declarations.
- `GenerateBlock(block *ast.BlockStmt) string`: Generates code for blocks of statements.
- `GenerateIf(ifStmt *ast.IfStmt) string`: Generates code for if statements.
- `GenerateWhile(whileStmt *ast.WhileStmt) string`: Generates code for while loops.
- `GenerateReturn(returnStmt *ast.ReturnStmt) string`: Generates code for return statements.
- `GenerateBinaryExpr(binaryExpr *ast.BinaryExpr) string`: Generates code for binary expressions.
- `GenerateUnaryExpr(unaryExpr *ast.UnaryExpr) string`: Generates code for unary expressions.
- `GenerateCall(callExpr *ast.CallExpr) string`: Generates code for function calls.
- `GenerateLiteral(literal ast.Expr) string`: Generates code for literal values.

### Function Interactions and Compiler Flow

1. **Initialization**: `main()` in main.go parses command-line arguments and determines input/output files.

2. **Parsing Phase**:
- `compileFile()` calls `loadSourceFile()` to read source code
- Source code is passed to `Parse()` in parser.go
- `Parse()` initializes ANTLR4 lexer and parser, creating a parse tree
- `NewParseTreeVisitor()` creates a visitor to traverse the parse tree
- `Visit()` starts the traversal process at the root of the parse tree
- Various `visitXXX()` methods in visitor.go construct AST nodes

3. **AST Construction Flow**:
- `visitProgram()` → creates Program node and calls `visitFunctionDecl()`
- `visitFunctionDecl()` → creates FunctionDecl nodes, calls `visitBlock()` for function bodies
- `visitBlock()` → processes statement sequences, calling `visitStatement()`
- `visitStatement()` → dispatches to specific statement visitors like `visitIfStmt()`, `visitExpressionStmt()`
- `visitExpression()` → processes expressions, building the expression tree

4. **Code Generation Phase**:
- AST is passed to `Generate()` function
- `Generate()` traverses AST calling appropriate generation methods
- `GenerateFunction()` for function declarations
- `GenerateStatement()` dispatches to statement-specific generators
- `GenerateExpression()` handles expression code generation
- Generated C code is returned as a string

5. **Output Phase**:
- `compileFile()` calls `writeOutputFile()` to save generated C code

### Error Handling

- Syntax errors are caught by the ErrorListener and formatted by `printError()`
- Semantic errors (type mismatches, undefined variables, etc.) are detected during AST construction
