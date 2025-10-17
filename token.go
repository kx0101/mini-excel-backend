package main

import (
	"fmt"
	"unicode"
)

type tokenType int

const (
	tokEOF tokenType = iota
	tokNumber
	tokIdent
	tokPlus
	tokMinus
	tokStar
	tokSlash
	tokLParen
	tokRParen
)

type token struct {
	typ tokenType
	val string
}

func tokenize(input string) []token {
	var tokens []token
	r := []rune(input)

	for i := 0; i < len(r); {
		c := r[i]

		switch {
		case unicode.IsSpace(c):
			i++

		case unicode.IsDigit(c):
			j := i

			for j < len(r) && (unicode.IsDigit(r[j]) || r[j] == '.') {
				j++
			}

			tokens = append(tokens, token{typ: tokNumber, val: string(r[i:j])})

			i = j

		case unicode.IsLetter(c):
			j := i

			for j < len(r) && (unicode.IsLetter(r[j]) || unicode.IsDigit(r[j])) {
				j++
			}

			tokens = append(tokens, token{typ: tokIdent, val: string(r[i:j])})

			i = j

		case c == '+':
			tokens = append(tokens, token{typ: tokPlus, val: "+"})
			i++

		case c == '-':
			tokens = append(tokens, token{typ: tokMinus, val: "-"})
			i++

		case c == '*':
			tokens = append(tokens, token{typ: tokStar, val: "*"})
			i++

		case c == '/':
			tokens = append(tokens, token{typ: tokSlash, val: "/"})
			i++

		case c == '(':
			tokens = append(tokens, token{typ: tokLParen, val: "("})
			i++

		case c == ')':
			tokens = append(tokens, token{typ: tokRParen, val: ")"})
			i++

		default:
			panic(fmt.Sprintf("unexpected char: %q", c))
		}
	}

	tokens = append(tokens, token{typ: tokEOF})
	return tokens
}
