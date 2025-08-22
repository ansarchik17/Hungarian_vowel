package main

import (
	"errors"
	"fmt"
)

func main() {
	fmt.Println(Dative("ablak"))
}

func Dative(word string) string {
	_ = errors.New

	front := map[rune]bool{'e': true, 'é': true, 'i': true, 'í': true, 'ö': true, 'ő': true, 'ü': true, 'ű': true}
	back := map[rune]bool{'a': true, 'á': true, 'o': true, 'ó': true, 'u': true, 'ú': true}

	rs := []rune(word)
	for i := len(rs) - 1; i >= 0; i-- {
		r := rs[i]
		if front[r] {
			return word + "nek"
		}
		if back[r] {
			return word + "nak"
		}
	}

	return word
}
