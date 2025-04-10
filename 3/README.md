# Minisoft Compiler

A compiler for the Minisoft programming language Implemented with go.

## Language Features

### Program Structure
- Programs start with `MainPrgrm` keyword followed by a program name
- The `Var` keyword must be present before variable declarations
- Program body is enclosed between `BeginPg` and `EndPg` keywords
- Each program must end with a semicolon

### Lexical Rules
- Identifiers must start with a letter
- After the first position, identifiers can only contain lowercase letters, numbers, and underscores
- Identifiers cannot exceed 14 characters
- Identifiers cannot end with an underscore
- Identifiers cannot have two successive underscores

### Data Types
- Integer (`Int`)
- Float (`Float`)

### Variable Declarations
- The `Var` keyword must be present before the declaration section
- Variables are declared using the `let` keyword followed by identifier(s) and type
- Multiple variables of the same type can be declared in one statement: `let x, y, z: Int;`
- Arrays are declared using square brackets: `let A: [Int; 10];`
- Constants are declared using `@define Const` followed by identifier, type, and value: `@define Const s: Int = 91;`
- Signed integers can be assigned to constants using parentheses: `@define Const s: Int = (-5);`

### Assignment
- Assignment uses the `:=` operator: `x := 5;`
- Array elements are assigned using: `array[index] := value;`

### Expressions and Conditions
- Arithmetic operators: `+`, `-`, `*`, `/`
- Comparison operators:
  - Less than: `<` (e.g., `x < y`)
  - Less than or equal: `<=` (e.g., `x <= y`)
  - Greater than: `>` (e.g., `x > y`)
  - Greater than or equal: `>=` (e.g., `x >= y`)
  - Equal to: `==` (e.g., `x == y`)
  - Not equal to: `!=` (e.g., `x != y`)
- Logical operators: `AND`, `OR`, `!`
- Conditions are expressions that evaluate to 1 (true) or 0 (false)
- Examples:
  - `x > y` (returns 1 if x is greater than y, 0 otherwise)
  - `(x > 0) AND (y > 0)` (returns 1 if both conditions are true)
  - `(x > 0) OR (y > 0)` (returns 1 if either condition is true)
  - `!(x < 0)` (returns 1 if x is not negative)

### Control Structures
- If-Then-Else conditions with parenthesized conditions: `if (condition) then { ... }`
- Do-While loops with parenthesized conditions: `do { ... } while (condition);`
- For loops with optional step: `for i from 1 to 10 step 2 do { ... }`

### Input/Output
- `input(x)` for reading values
- `output("message", variable)` for displaying values with messages

### Comments
- Single-line comments: `< !- comment -!>`
- Multi-line comments: `{-- comment --}`

## Building and Running

### Prerequisites
- Go 1.16 or later
- ANTLR 4.13.2

### Build Steps
1. Generate parser code:
   ```
   java -jar antlr-4.13.2-complete.jar -Dlanguage=Go -o parser grammar/MinisoftLexer.g4
   java -jar antlr-4.13.2-complete.jar -Dlanguage=Go -o parser grammar/MinisoftParser.g4
   ```

2. Build the compiler:
   ```
   go build -o minisoft
   ```

### Usage
```
./minisoft [options] <source_file>
```

Options:
- `file.ms`: compiles the file
- `-repl [lexer | parser]`: runs repl
- `-debug`: Enable debug mode   // not yet implemented
- `-run`: Run the compiled program // not yet

## Example
```
MainPrgrm example;

Var
let x: Int;
let y, z: Int;
let a: Float;
let b: [Int; 10];
@define Const pi: Float = 3.14;
@define Const negative_value: Int = (-5);

BeginPg
    x := 10;
    b[0] := 1;
    input(x);
    if ((x > 0) AND (y > 0)) then {
        output("Both x and y are positive");
    }
    do {
        x := x - 1;
        output("Countdown: ", x);
    } while ((x > 0) AND (y > 0));
EndPg; 