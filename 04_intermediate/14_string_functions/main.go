package main

import (
	"fmt"
	"strings"
)

func main() {
	//string functions
	s := "Hello, World!"
	fmt.Println("Length of string:", len(s))
	fmt.Println("Substring:", s[7:12])
	fmt.Println("Uppercase:", strings.ToUpper(s))
	fmt.Println("Lowercase:", strings.ToLower(s))
	fmt.Println("Contains 'World':", strings.Contains(s, "World"))
	fmt.Println("Index of 'o':", strings.Index(s, "o"))
	fmt.Println("Replace 'World' with 'Go':", strings.Replace(s, "World", "Go", 1))

	secondString := "Go Go Go!"
	//Replace all occurrences of "Go" with "Golang"
	fmt.Println("Replace all occurrences of 'Go' with 'Golang':", strings.ReplaceAll(secondString, "Go", "Golang"))
	//You can do the same withstrings.Replace with -1	as the last argument, which means replace all occurrences.
	fmt.Println("Replace all occurrences of 'Go' with 'Golang':", strings.Replace(secondString, "Go", "Golang", -1))
}
