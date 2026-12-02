package main

import (
	"fmt"

	"golang.org/x/text/language"
)

func Greet(n string) string { return "hi " + n }

func main() { fmt.Println(Greet(language.English.String())) }
