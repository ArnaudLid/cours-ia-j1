package main

import "fmt"

func compteur() func() int {
	a, b := 0, 1
	return func() int {
		r := a
		a, b = b, a+b
		return r
	}
}

func main() {
	c := compteur()
	for i := 0; i < 7; i++ {
		fmt.Print(c(), " ")
	}
}
