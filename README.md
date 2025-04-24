# MiniSoft compiler

MiniSoft is a teaching language created at USTHB. The Go compiler in [3/](3/) parses MiniSoft, checks declarations and types, and generates C99. The web editor runs the same parser and checker locally through WebAssembly. Directories `1/` and `2/` contain earlier compiler experiments.

[Open the MiniSoft browser editor](https://mimobn.github.io/miniSoft-compiler/)

## Run the tutorial

Install Go 1.24 or newer and a C99 compiler such as GCC. From the repository root:

```sh
cd 3
go test ./...
go run . -run examples/tutorial.ms
```

The tutorial defines a typed function, calls it in a loop, stores each result in an array, and prints:

```text
Square: 1
Square: 4
Square: 9
```

Change the array length from 3 to 2 and run again to see the bounds check. Change the function's return expression to `1.5` to see a type diagnostic before execution.

## Compiler milestones

| Component | Implementation |
| --- | --- |
| Lexer and parser | ANTLR lexer, recursive-descent parser, source positions, both comment forms, AST and Go tests |
| Semantic checks | Symbol tables, declarations, typed function arguments and returns, array indexing, assignment and input restrictions |
| Native compiler | C99 generation, optional execution, lexer and expression REPLs, JSON syntax-tree debugging |
| Web editor | Live syntax and semantic checks, expandable AST, standard Go WebAssembly build |
| Distribution | GitHub Pages workflow, language reference and runnable tutorial |

[Language, CLI and web editor guide](3/README.md)
