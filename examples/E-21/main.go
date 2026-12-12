package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
)

func main() {
	f, e := parser.ParseFile(token.NewFileSet(), "demo.go", "package p; func f(){println(1)}", 0)
	if e != nil {
		panic(e)
	}
	ast.Inspect(f, func(n ast.Node) bool {
		if _, ok := n.(*ast.CallExpr); ok {
			fmt.Println("call")
		}
		return true
	})
}
