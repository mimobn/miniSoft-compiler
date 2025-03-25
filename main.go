package main

import "fmt"

func main() {
	code := "print(42);"
	tokens := tokenize(code)
	fmt.Println(tokens) // Output the tokenized result
}
