package main

import (
	"encoding/json"
	"minisoft-compiler/ast"
	"minisoft-compiler/codegen"
	"minisoft-compiler/parser"
	"syscall/js"
)

type result struct {
	Error string    `json:"error,omitempty"`
	Tree  *ast.Tree `json:"tree,omitempty"`
}

func check(_ js.Value, args []js.Value) any {
	var r result
	p, err := parser.NewParser().Parse(args[0].String())
	if err == nil {
		_, err = codegen.Compile(p)
		t := p.Tree()
		r.Tree = &t
	}
	if err != nil {
		r.Error = err.Error()
	}
	data, _ := json.Marshal(r)
	return string(data)
}
func main() { js.Global().Set("checkMiniSoft", js.FuncOf(check)); select {} }
