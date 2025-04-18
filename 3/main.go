package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"minisoft-compiler/codegen"
	"minisoft-compiler/parser"
	"minisoft-compiler/repl"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	if err := cli(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func cli() error {
	mode := flag.String("repl", "", "lexer or parser")
	debug := flag.Bool("debug", false, "print the AST to stderr")
	run := flag.Bool("run", false, "compile and execute the program")
	out := flag.String("o", "", "output C file")
	flag.Parse()
	if *mode != "" {
		switch strings.ToLower(*mode) {
		case "lexer":
			repl.StartLexerREPL(os.Stdin, os.Stdout)
		case "parser":
			repl.StartParserREPL(os.Stdin, os.Stdout)
		default:
			return fmt.Errorf("unknown REPL mode %q", *mode)
		}
		return nil
	}
	if flag.NArg() != 1 {
		return fmt.Errorf("usage: minisoft [options] file.ms")
	}
	src := flag.Arg(0)
	p, err := parser.NewParser().ParseFile(src)
	if err != nil {
		return err
	}
	code, err := codegen.Compile(p)
	if err != nil {
		return err
	}
	if *debug {
		enc := json.NewEncoder(os.Stderr)
		enc.SetIndent("", "  ")
		if err := enc.Encode(p.Tree()); err != nil {
			return err
		}
	}
	if *out == "" {
		*out = filepath.Join("build", filepath.Base(src)+".c")
	}
	srcInfo, err := os.Stat(src)
	if err != nil {
		return err
	}
	if info, err := os.Stat(*out); err == nil && os.SameFile(srcInfo, info) {
		return fmt.Errorf("output path points to source")
	}
	if err := os.MkdirAll(filepath.Dir(*out), 0755); err != nil {
		return err
	}
	if err := os.WriteFile(*out, []byte(code), 0644); err != nil {
		return err
	}
	if !*run {
		fmt.Println(*out)
		return nil
	}
	dir, err := os.MkdirTemp("", "minisoft-run-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	exe := filepath.Join(dir, "program.exe")
	cc := os.Getenv("CC")
	if cc == "" {
		cc = "gcc"
	}
	path, err := filepath.Abs(*out)
	if err != nil {
		return err
	}
	build := exec.Command(cc, "-std=c99", "-x", "c", path, "-o", exe)
	build.Stderr = os.Stderr
	if err := build.Run(); err != nil {
		return fmt.Errorf("C compilation: %w", err)
	}
	cmd := exec.Command(exe)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
