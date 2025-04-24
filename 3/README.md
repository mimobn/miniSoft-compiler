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

## Functions

Declare functions in the Var section. Parameters and the return value have explicit types. A function body contains a single return expression. Functions can call other declared functions.

~~~text
let square = fn(x: Int): Int { return x * x; };
~~~

An Int value can be used where a Float is expected. Assigning a Float to an Int is an error. Integer literals range from -32768 to 32767. Scalars and arrays start at zero. Array indices start at zero and are checked at runtime. A for-loop introduces a local Int counter. The loop includes its end value and accepts positive and negative steps.

Integer division truncates toward zero. If the divisor evaluates to zero, the native program prints the source line and column and exits with an error.

## Build and run

Use Go 1.24 or newer. Run these commands from this directory. The generated parser is included. To regenerate it after changing the grammar, run generate.bat or its Java command on another platform.

~~~sh
go test ./...
go run . examples/tutorial.ms
go run . -o tutorial.c examples/tutorial.ms
go run . -run examples/tutorial.ms
go run . -debug examples/tutorial.ms
go run . -repl parser
go run . -repl lexer
~~~

Compilation writes C99 to build/<source filename>.c by default. The -run option invokes gcc, or the executable named by CC, and forwards standard input and output. The -debug option writes the JSON syntax tree to standard error. Use go build . to build the current native executable.

## Browser editor

Build the editor using the Go toolchain. In PowerShell:

~~~powershell
$env:GOOS = "js"
$env:GOARCH = "wasm"
go build -trimpath -ldflags="-s -w" -o web/compiler.wasm ./cmd/editor
Remove-Item Env:GOOS, Env:GOARCH
Copy-Item "$(go env GOROOT)/lib/wasm/wasm_exec.js" web/
python -m http.server 8000 --directory web
~~~

Open http://localhost:8000. Edit the sample or paste a program. The editor checks it as you type and shows the expandable syntax tree. For example, replace the loop's output expression with an undeclared name to see its line and column.

For GitHub Pages, choose GitHub Actions under Settings ? Pages. The repository workflow tests the compiler, builds the editor and deploys it on pushes to main or a manual dispatch.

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