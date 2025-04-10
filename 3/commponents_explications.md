# Minisoft Compiler Components Explanation

## Overview
This document provides a detailed explanation of the Minisoft compiler's components and their interactions. The compiler is written in Go and translates Minisoft code into C code.

## Core Components

### 1. Main Entry Point (`main.go`)
The main file serves as the orchestrator for the entire compilation process.

#### Key Functions:
```go
func main() {
    // Parse command line flags
    replMode := flag.String("repl", "", "REPL mode: 'lexer' or 'parser'")
    flag.Parse()

    // Handle REPL mode
    if *replMode != "" {
        switch strings.ToLower(*replMode) {
        case "lexer":
            repl.StartLexerREPL(os.Stdin, os.Stdout)
        case "parser":
            repl.StartParserREPL(os.Stdin, os.Stdout)
        default:
            fmt.Println("Invalid REPL mode. Use 'lexer' or 'parser'")
            os.Exit(1)
        }
        return
    }

    // Check if a file was provided
    if len(flag.Args()) == 0 {
        fmt.Println("Please provide a Minisoft source file")
        os.Exit(1)
    }

    // Create parser and parse the file
    p := parser.NewParser()
    program, err := p.ParseFile(flag.Args()[0])
    if err != nil {
        fmt.Printf("Error parsing file: %v\n", err)
        os.Exit(1)
    }
}
```

### 2. Parser Module (`parser/parser.go`)
Handles the conversion of source code into an Abstract Syntax Tree (AST).

#### Key Components:
```go
type Parser struct {
    visitor *ASTVisitor
}

func NewParser() *Parser {
    return &Parser{
        visitor: NewASTVisitor(),
    }
}

func (p *Parser) ParseFile(filename string) (*ast.Program, error) {
    // Create an input stream from the file
    input, err := antlr.NewFileStream(filename)
    if err != nil {
        return nil, err
    }

    // Create a lexer
    lexer := NewMinisoftLexer(input)
    stream := antlr.NewCommonTokenStream(lexer, 0)

    // Create a parser
    parser := NewMinisoftParser(stream)

    // Get the root of the parse tree
    tree := parser.Program()

    // Visit the parse tree and build the AST
    result := p.visitor.Visit(tree)
    if program, ok := result.(*ast.Program); ok {
        return program, nil
    }

    return nil, nil
}
```

### 3. AST Definition (`ast/ast.go`, `ast/statements.go`, and `ast/expressions.go`)
Defines the structure of the Abstract Syntax Tree.

#### Base Interfaces:
```go
// Node represents a node in the Abstract Syntax Tree
type Node interface {
    TokenLiteral() string
}

// Statement represents a statement node
type Statement interface {
    Node
    statementNode()
}

// Expression represents an expression node
type Expression interface {
    Node
    expressionNode()
}

// Program represents the root node of the AST
type Program struct {
    Statements []Statement
}

func (p *Program) TokenLiteral() string {
    if len(p.Statements) > 0 {
        return p.Statements[0].TokenLiteral()
    }
    return ""
}
```

#### Expression Types:
```go
// BinaryExpression represents a binary operation
type BinaryExpression struct {
    Left     Expression
    Operator string
    Right    Expression
}

func (e *BinaryExpression) expressionNode()      {}
func (e *BinaryExpression) TokenLiteral() string { return e.Operator }

// UnaryExpression represents a unary operation
type UnaryExpression struct {
    Operator string
    Operand  Expression
}

func (e *UnaryExpression) expressionNode()      {}
func (e *UnaryExpression) TokenLiteral() string { return e.Operator }

// IdentifierExpression represents a variable reference
type IdentifierExpression struct {
    Name  string
    Index Expression // nil for simple variables, non-nil for array elements
}

func (e *IdentifierExpression) expressionNode()      {}
func (e *IdentifierExpression) TokenLiteral() string { return e.Name }

// IntegerLiteral represents an integer constant
type IntegerLiteral struct {
    Value int64
}

func (e *IntegerLiteral) expressionNode()      {}
func (e *IntegerLiteral) TokenLiteral() string { return "INT" }

// FloatLiteral represents a floating-point constant
type FloatLiteral struct {
    Value float64
}

func (e *FloatLiteral) expressionNode()      {}
func (e *FloatLiteral) TokenLiteral() string { return "FLOAT" }

// StringLiteral represents a string constant
type StringLiteral struct {
    Value string
}

func (e *StringLiteral) expressionNode()      {}
func (e *StringLiteral) TokenLiteral() string { return "STRING" }
```

### 4. Visitor Implementation (`parser/visitor.go` and ANTLR4 Generated Code)
Implements the visitor pattern for AST construction.

#### Base Visitor and Listener:
```go
// BaseMinisoftParserListener is a complete listener for a parse tree
type BaseMinisoftParserListener struct{}

// BaseMinisoftParserVisitor is a base visitor for a parse tree
type BaseMinisoftParserVisitor struct {
    *antlr.BaseParseTreeVisitor
}

// MinisoftParserListener is a complete listener interface
type MinisoftParserListener interface {
    antlr.ParseTreeListener
    EnterProgram(c *ProgramContext)
    ExitProgram(c *ProgramContext)
    EnterBlock(c *BlockContext)
    ExitBlock(c *BlockContext)
    // ... other enter/exit methods
}

// MinisoftParserVisitor is a complete visitor interface
type MinisoftParserVisitor interface {
    antlr.ParseTreeVisitor
    VisitProgram(ctx *ProgramContext) interface{}
    VisitBlock(ctx *BlockContext) interface{}
    VisitDeclaration(ctx *DeclarationContext) interface{}
    // ... other visit methods
}
```

### 5. Code Generation (`codegen/generator.go`)

#### `Generate(program *ast.Program) error`
- **Purpose**: Generates C code from AST
- **Parameters**: `program`: AST Program node
- **Returns**: Error if generation fails
- **Description**:
  - Writes C header includes
  - Generates main function
  - Processes program statements
  - Handles indentation and formatting

**Implementation:**
```go
func (g *Generator) Generate(program *ast.Program) error {
    // Write the header
    if err := g.WriteLine("#include <stdio.h>"); err != nil {
        return err
    }
    if err := g.WriteLine("#include <stdlib.h>"); err != nil {
        return err
    }
    if err := g.WriteLine(""); err != nil {
        return err
    }

    // Write the main function
    if err := g.WriteLine("int main() {"); err != nil {
        return err
    }
    g.Indent()

    // Write the program
    for _, stmt := range program.Statements {
        if err := g.generateStatement(stmt); err != nil {
            return err
        }
    }

    // Write the return statement
    if err := g.WriteLine("return 0;"); err != nil {
        return err
    }
    g.Unindent()
    if err := g.WriteLine("}"); err != nil {
        return err
    }

    return nil
}
```

#### `generateStatement(stmt ast.Statement) error`
- **Purpose**: Generates C code for statements
- **Parameters**: `stmt`: AST Statement node
- **Returns**: Error if generation fails
- **Description**: Dispatches to appropriate statement generator

**Implementation:**
```go
func (g *Generator) generateStatement(stmt ast.Statement) error {
    switch s := stmt.(type) {
    case *ast.AssignmentStatement:
        return g.generateAssignment(s)
    case *ast.IfStatement:
        return g.generateIf(s)
    case *ast.WhileStatement:
        return g.generateWhile(s)
    case *ast.ForStatement:
        return g.generateFor(s)
    case *ast.InputStatement:
        return g.generateInput(s)
    case *ast.OutputStatement:
        return g.generateOutput(s)
    default:
        return fmt.Errorf("unknown statement type: %T", stmt)
    }
}
```

#### `generateAssignment(stmt *ast.AssignmentStatement) error`
- **Purpose**: Generates C code for assignments
- **Parameters**: `stmt`: Assignment statement node
- **Returns**: Error if generation fails
- **Description**: Generates C assignment code

**Implementation:**
```go
func (g *Generator) generateAssignment(stmt *ast.AssignmentStatement) error {
    // TODO: Implement assignment generation
    return nil
}
```

#### `generateIf(stmt *ast.IfStatement) error`
- **Purpose**: Generates C code for if statements
- **Parameters**: `stmt`: If statement node
- **Returns**: Error if generation fails
- **Description**: Generates C if-else code

**Implementation:**
```go
func (g *Generator) generateIf(stmt *ast.IfStatement) error {
    // TODO: Implement if statement generation
    return nil
}
```

#### `generateWhile(stmt *ast.WhileStatement) error`
- **Purpose**: Generates C code for while loops
- **Parameters**: `stmt`: While statement node
- **Returns**: Error if generation fails
- **Description**: Generates C while loop code

**Implementation:**
```go
func (g *Generator) generateWhile(stmt *ast.WhileStatement) error {
    // TODO: Implement while statement generation
    return nil
}
```

#### `generateFor(stmt *ast.ForStatement) error`
- **Purpose**: Generates C code for for loops
- **Parameters**: `stmt`: For statement node
- **Returns**: Error if generation fails
- **Description**: Generates C for loop code

**Implementation:**
```go
func (g *Generator) generateFor(stmt *ast.ForStatement) error {
    // TODO: Implement for statement generation
    return nil
}
```

#### `generateInput(stmt *ast.InputStatement) error`
- **Purpose**: Generates C code for input statements
- **Parameters**: `stmt`: Input statement node
- **Returns**: Error if generation fails
- **Description**: Generates C scanf code

**Implementation:**
```go
func (g *Generator) generateInput(stmt *ast.InputStatement) error {
    // TODO: Implement input statement generation
    return nil
}
```

#### `generateOutput(stmt *ast.OutputStatement) error`
- **Purpose**: Generates C code for output statements
- **Parameters**: `stmt`: Output statement node
- **Returns**: Error if generation fails
- **Description**: Generates C printf code

**Implementation:**
```go
func (g *Generator) generateOutput(stmt *ast.OutputStatement) error {
    // TODO: Implement output statement generation
    return nil
}
```

## Compilation Pipeline

1. **Source Loading**
   ```go
   // In main.go
   p := parser.NewParser()
   program, err := p.ParseFile(flag.Args()[0])
   ```

2. **Parsing**
   ```go
   // In parser/parser.go
   lexer := NewMinisoftLexer(input)
   stream := antlr.NewCommonTokenStream(lexer, 0)
   parser := NewMinisoftParser(stream)
   tree := parser.Program()
   ```

3. **AST Construction**
   ```go
   // In parser/parser.go
   result := p.visitor.Visit(tree)
   if program, ok := result.(*ast.Program); ok {
       return program, nil
   }
   ```

4. **Code Generation**
   ```go
   // In codegen/generator.go
   generator := NewGenerator(outputPath)
   err := generator.Generate(program)
   ```

5. **Error Handling**
   ```go
   // In error/error.go
   collector := NewErrorCollector()
   collector.AddError(SyntacticalError, "Unexpected token", line, column, context)
   ```

## Type System

The compiler supports:
- Basic types (int, float, string, bool)
- Arrays
- Function types
- Type checking and conversion

Example type definitions:
```go
// In ast/ast.go
type Type interface {
    String() string
}

type BasicType struct {
    Name string
}

type ArrayType struct {
    ElementType Type
    Size        int
}

type FunctionType struct {
    Parameters []Type
    ReturnType Type
}
```

## Best Practices

1. **Code Organization**
   - Clear separation of concerns
   - Modular design
   - Consistent error handling

2. **Performance Considerations**
   - Efficient AST traversal
   - Minimal memory allocation
   - Optimized code generation

3. **Maintainability**
   - Clear documentation
   - Consistent coding style
   - Comprehensive error messages 

## Functions and Components Reference

### 1. Main Entry Point (`main.go`)

#### `main()`
- **Purpose**: Entry point of the compiler
- **Parameters**: None
- **Returns**: None
- **Description**: 
  - Parses command line flags for REPL mode
  - Handles file input validation
  - Creates parser and initiates compilation process
  - Manages error handling and program exit codes

**Implementation:**
```go
func main() {
    // Parse command line flags
    replMode := flag.String("repl", "", "REPL mode: 'lexer' or 'parser'")
    flag.Parse()

    // Handle REPL mode
    if *replMode != "" {
        switch strings.ToLower(*replMode) {
        case "lexer":
            repl.StartLexerREPL(os.Stdin, os.Stdout)
        case "parser":
            repl.StartParserREPL(os.Stdin, os.Stdout)
        default:
            fmt.Println("Invalid REPL mode. Use 'lexer' or 'parser'")
            os.Exit(1)
        }
        return
    }

    // Check if a file was provided
    if len(flag.Args()) == 0 {
        fmt.Println("Please provide a Minisoft source file")
        os.Exit(1)
    }

    // Create parser and parse the file
    p := parser.NewParser()
    program, err := p.ParseFile(flag.Args()[0])
    if err != nil {
        fmt.Printf("Error parsing file: %v\n", err)
        os.Exit(1)
    }
}
```

#### `compileFile(inputPath string, outputPath string) error`
- **Purpose**: Coordinates the compilation of a single source file
- **Parameters**: 
  - `inputPath`: Path to the source file
  - `outputPath`: Path for the output C file
- **Returns**: Error if compilation fails
- **Description**:
  - Loads source file
  - Parses source into AST
  - Generates C code
  - Writes output file

**Implementation:**
```go
func compileFile(inputPath string, outputPath string) error {
    // Load source file
    source, err := ioutil.ReadFile(inputPath)
    if err != nil {
        return fmt.Errorf("error reading source file: %v", err)
    }

    // Create parser and parse
    p := parser.NewParser()
    program, err := p.ParseFile(inputPath)
    if err != nil {
        return fmt.Errorf("error parsing file: %v", err)
    }

    // Generate C code
    generator := codegen.NewGenerator(outputPath)
    if err := generator.Generate(program); err != nil {
        return fmt.Errorf("error generating code: %v", err)
    }

    return nil
}
```

### 2. Parser Module (`parser/parser.go`)

#### `NewParser() *Parser`
- **Purpose**: Creates a new parser instance
- **Parameters**: None
- **Returns**: Pointer to a new Parser
- **Description**: Initializes parser with a new AST visitor

**Implementation:**
```go
func NewParser() *Parser {
    return &Parser{
        visitor: NewASTVisitor(),
    }
}
```

#### `ParseFile(filename string) (*ast.Program, error)`
- **Purpose**: Parses a source file into an AST
- **Parameters**: `filename`: Path to the source file
- **Returns**: AST Program node or error
- **Description**:
  - Creates input stream from file
  - Initializes lexer and parser
  - Builds parse tree
  - Visits parse tree to construct AST

**Implementation:**
```go
func (p *Parser) ParseFile(filename string) (*ast.Program, error) {
    // Create an input stream from the file
    input, err := antlr.NewFileStream(filename)
    if err != nil {
        return nil, err
    }

    // Create a lexer
    lexer := NewMinisoftLexer(input)
    stream := antlr.NewCommonTokenStream(lexer, 0)

    // Create a parser
    parser := NewMinisoftParser(stream)

    // Get the root of the parse tree
    tree := parser.Program()

    // Visit the parse tree and build the AST
    result := p.visitor.Visit(tree)
    if program, ok := result.(*ast.Program); ok {
        return program, nil
    }

    return nil, nil
}
```

### 3. AST Visitor (`parser/visitor.go`)

#### `NewASTVisitor() *ASTVisitor`
- **Purpose**: Creates a new AST visitor
- **Parameters**: None
- **Returns**: Pointer to a new ASTVisitor
- **Description**: Initializes visitor with base ANTLR visitor

**Implementation:**
```go
func NewASTVisitor() *ASTVisitor {
    return &ASTVisitor{
        BaseMinisoftParserVisitor: &BaseMinisoftParserVisitor{},
    }
}
```

#### `Visit(node interface{}) interface{}`
- **Purpose**: Main visitor entry point
- **Parameters**: `node`: Parse tree node to visit
- **Returns**: AST node or nil
- **Description**: Dispatches to appropriate visit method based on node type

**Implementation:**
```go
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
```

#### `VisitProgram(ctx *ProgramContext) interface{}`
- **Purpose**: Visits program node
- **Parameters**: `ctx`: Program context from parse tree
- **Returns**: AST Program node
- **Description**: Constructs program node and processes instructions

**Implementation:**
```go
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
```

#### `VisitInstruction(ctx *InstructionContext) interface{}`
- **Purpose**: Visits instruction node
- **Parameters**: `ctx`: Instruction context
- **Returns**: AST Statement node
- **Description**: Dispatches to appropriate statement visitor

**Implementation:**
```go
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
```

#### `VisitDeclaration(ctx *DeclarationContext) interface{}`
- **Purpose**: Visits declaration node
- **Parameters**: `ctx`: Declaration context
- **Returns**: AST Declaration node
- **Description**: Processes variable and constant declarations

**Implementation:**
```go
func (v *ASTVisitor) VisitDeclaration(ctx *DeclarationContext) interface{} {
    // TODO: Implement declaration visitor
    return nil
}
```

#### `VisitAffectation(ctx *AffectationContext) interface{}`
- **Purpose**: Visits assignment node
- **Parameters**: `ctx`: Assignment context
- **Returns**: AST AssignmentStatement node
- **Description**: Processes variable assignments

**Implementation:**
```go
func (v *ASTVisitor) VisitAffectation(ctx *AffectationContext) interface{} {
    // TODO: Implement assignment visitor
    return nil
}
```

#### `VisitExpression(ctx *ExpressionContext) interface{}`
- **Purpose**: Visits expression node
- **Parameters**: `ctx`: Expression context
- **Returns**: AST Expression node
- **Description**: Processes expressions and builds expression tree

**Implementation:**
```go
func (v *ASTVisitor) VisitExpression(ctx *ExpressionContext) interface{} {
    // TODO: Implement expression visitor
    return nil
}
```

#### `VisitCondition(ctx *ConditionContext) interface{}`
- **Purpose**: Visits if statement node
- **Parameters**: `ctx`: If statement context
- **Returns**: AST IfStatement node
- **Description**: Processes if statements and their blocks

**Implementation:**
```go
func (v *ASTVisitor) VisitCondition(ctx *ConditionContext) interface{} {
    // TODO: Implement if statement visitor
    return nil
}
```

#### `VisitBoucleDo(ctx *BoucleDoContext) interface{}`
- **Purpose**: Visits while statement node
- **Parameters**: `ctx`: While statement context
- **Returns**: AST WhileStatement node
- **Description**: Processes while loops and their bodies

**Implementation:**
```go
func (v *ASTVisitor) VisitBoucleDo(ctx *BoucleDoContext) interface{} {
    // TODO: Implement while statement visitor
    return nil
}
```

#### `VisitBoucleFor(ctx *BoucleForContext) interface{}`
- **Purpose**: Visits for statement node
- **Parameters**: `ctx`: For statement context
- **Returns**: AST ForStatement node
- **Description**: Processes for loops and their components

**Implementation:**
```go
func (v *ASTVisitor) VisitBoucleFor(ctx *BoucleForContext) interface{} {
    // TODO: Implement for statement visitor
    return nil
}
```

#### `VisitLecture(ctx *LectureContext) interface{}`
- **Purpose**: Visits input statement node
- **Parameters**: `ctx`: Input statement context
- **Returns**: AST InputStatement node
- **Description**: Processes input statements

**Implementation:**
```go
func (v *ASTVisitor) VisitLecture(ctx *LectureContext) interface{} {
    // TODO: Implement input statement visitor
    return nil
}
```

#### `VisitEcriture(ctx *EcritureContext) interface{}`
- **Purpose**: Visits output statement node
- **Parameters**: `ctx`: Output statement context
- **Returns**: AST OutputStatement node
- **Description**: Processes output statements

**Implementation:**
```go
func (v *ASTVisitor) VisitEcriture(ctx *EcritureContext) interface{} {
    // TODO: Implement output statement visitor
    return nil
}
```

### 4. AST Node Types (`ast/`)

#### Base Interfaces
- `Node`: Base interface for all AST nodes
  - `TokenLiteral() string`: Returns token literal
- `Statement`: Interface for statement nodes
  - `statementNode()`: Marks node as statement
- `Expression`: Interface for expression nodes
  - `expressionNode()`: Marks node as expression

#### Statement Types
- `AssignmentStatement`: Variable assignment
  - Fields: Target, Index, Value
- `IfStatement`: If-else statement
  - Fields: Condition, ThenBody, ElseBody
- `WhileStatement`: While loop
  - Fields: Condition, Body
- `ForStatement`: For loop
  - Fields: Variable, From, To, Step, Body
- `InputStatement`: Input operation
  - Fields: Target, Index
- `OutputStatement`: Output operation
  - Fields: Message, Expression

#### Expression Types
- `BinaryExpression`: Binary operations
  - Fields: Left, Operator, Right
- `UnaryExpression`: Unary operations
  - Fields: Operator, Operand
- `IdentifierExpression`: Variable references
  - Fields: Name, Index
- `IntegerLiteral`: Integer constants
  - Fields: Value
- `FloatLiteral`: Floating-point constants
  - Fields: Value
- `StringLiteral`: String constants
  - Fields: Value

### 5. ANTLR4 Generated Code

#### Base Classes
- `