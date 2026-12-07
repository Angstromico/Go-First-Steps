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
}
