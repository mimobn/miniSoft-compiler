package codegen

import (
	"fmt"
	"os"
	"path/filepath"

	"minisoft-compiler/ast"
)

// Generator represents a code generator
type Generator struct {
	outputFile *os.File
	indent     int
}

// NewGenerator creates a new Generator
func NewGenerator(outputPath string) (*Generator, error) {
	// Create the output directory if it doesn't exist
	if err := os.MkdirAll(filepath.Dir(outputPath), 0755); err != nil {
		return nil, fmt.Errorf("error creating output directory: %v", err)
	}

	// Create the output file
	file, err := os.Create(outputPath)
	if err != nil {
		return nil, fmt.Errorf("error creating output file: %v", err)
	}

	return &Generator{
		outputFile: file,
		indent:     0,
	}, nil
}

// Close closes the output file
func (g *Generator) Close() error {
	return g.outputFile.Close()
}

// Write writes a string to the output file
func (g *Generator) Write(s string) error {
	_, err := g.outputFile.WriteString(s)
	return err
}

// WriteIndent writes the current indentation to the output file
func (g *Generator) WriteIndent() error {
	for i := 0; i < g.indent; i++ {
		if err := g.Write("  "); err != nil {
			return err
		}
	}
	return nil
}

// WriteLine writes a line to the output file
func (g *Generator) WriteLine(s string) error {
	if err := g.WriteIndent(); err != nil {
		return err
	}
	return g.Write(s + "\n")
}

// Indent increases the indentation level
func (g *Generator) Indent() {
	g.indent++
}

// Unindent decreases the indentation level
func (g *Generator) Unindent() {
	if g.indent > 0 {
		g.indent--
	}
}

// Generate generates C code from an AST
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

// generateStatement generates C code for a statement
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

// generateAssignment generates C code for an assignment statement
func (g *Generator) generateAssignment(stmt *ast.AssignmentStatement) error {
	// TODO: Implement assignment generation
	return nil
}

// generateIf generates C code for an if statement
func (g *Generator) generateIf(stmt *ast.IfStatement) error {
	// TODO: Implement if statement generation
	return nil
}

// generateWhile generates C code for a while statement
func (g *Generator) generateWhile(stmt *ast.WhileStatement) error {
	// TODO: Implement while statement generation
	return nil
}

// generateFor generates C code for a for statement
func (g *Generator) generateFor(stmt *ast.ForStatement) error {
	// TODO: Implement for statement generation
	return nil
}

// generateInput generates C code for an input statement
func (g *Generator) generateInput(stmt *ast.InputStatement) error {
	// TODO: Implement input statement generation
	return nil
}

// generateOutput generates C code for an output statement
func (g *Generator) generateOutput(stmt *ast.OutputStatement) error {
	// TODO: Implement output statement generation
	return nil
}
