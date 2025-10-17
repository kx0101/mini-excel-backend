package main

import (
	"reflect"
	"testing"
)

func TestTokenize(t *testing.T) {
	tests := []struct {
		input    string
		expected []token
	}{
		{
			input: "42",
			expected: []token{
				{typ: tokNumber, val: "42"},
				{typ: tokEOF},
			},
		},
		{
			input: "x + 1",
			expected: []token{
				{typ: tokIdent, val: "x"},
				{typ: tokPlus, val: "+"},
				{typ: tokNumber, val: "1"},
				{typ: tokEOF},
			},
		},
		{
			input: "(a1 - b2) * 3.5 / 2",
			expected: []token{
				{typ: tokLParen, val: "("},
				{typ: tokIdent, val: "a1"},
				{typ: tokMinus, val: "-"},
				{typ: tokIdent, val: "b2"},
				{typ: tokRParen, val: ")"},
				{typ: tokStar, val: "*"},
				{typ: tokNumber, val: "3.5"},
				{typ: tokSlash, val: "/"},
				{typ: tokNumber, val: "2"},
				{typ: tokEOF},
			},
		},
		{
			input: " ",
			expected: []token{
				{typ: tokEOF},
			},
		},
		{
			input: "foo123",
			expected: []token{
				{typ: tokIdent, val: "foo123"},
				{typ: tokEOF},
			},
		},
	}

	for _, tt := range tests {
		got := tokenize(tt.input)

		if !reflect.DeepEqual(got, tt.expected) {
			t.Errorf("tokenize(%q) \n= %v, expected \n= %v", tt.input, got, tt.expected)
		}
	}
}
