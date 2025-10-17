package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type parser struct {
	tokens []token
	pos    int
	sheet  *Sheet
}

func (p *parser) curr() token {
	return p.tokens[p.pos]
}

func (p *parser) consume(t tokenType) token {
	if p.curr().typ != t {
		panic(fmt.Sprintf("expected %v, got %v", t, p.curr().typ))
	}

	tok := p.curr()
	p.pos++

	return tok
}

func (p *parser) parseExpression() (float64, error) {
	left, err := p.parseMulDiv()
	if err != nil {
		return 0, err
	}

	for {
		switch p.curr().typ {
		case tokPlus:
			p.consume(tokPlus)
			right, err := p.parseMulDiv()
			if err != nil {
				return 0, err
			}

			left += right
		case tokMinus:
			p.consume(tokMinus)
			right, err := p.parseMulDiv()
			if err != nil {
				return 0, err
			}

			left -= right
		default:
			return left, nil
		}
	}
}

func (p *parser) parseMulDiv() (float64, error) {
	left, err := p.parsePrimary()
	if err != nil {
		return 0, err
	}

	for {
		switch p.curr().typ {
		case tokStar:
			p.consume(tokStar)
			right, err := p.parsePrimary()
			if err != nil {
				return 0, err
			}

			left *= right
		case tokSlash:
			p.consume(tokSlash)
			right, err := p.parsePrimary()
			if err != nil {
				return 0, err
			}

			left /= right
		default:
			return left, nil
		}
	}
}

func (p *parser) parsePrimary() (float64, error) {
	switch p.curr().typ {
	case tokNumber:
		t := p.consume(tokNumber)
		return strconv.ParseFloat(t.val, 64)
	case tokIdent:
		name := strings.ToUpper(p.consume(tokIdent).val)
		v, err := p.sheet.GetCell(name)
		if err != nil {
			return 0, err
		}

		switch val := v.(type) {
		case float64:
			return val, nil
		case int:
			return float64(val), nil
		case bool:
			if val {
				return 1, nil
			}

			return 0, nil
		case string:
			num, err := strconv.ParseFloat(val, 64)
			if err != nil {
				return 0, errors.New("cannot convert string to number: " + val)
			}

			return num, nil
		default:
			return 0, fmt.Errorf("unsupported type for %s", name)
		}
	case tokLParen:
		p.consume(tokLParen)
		val, err := p.parseExpression()
		if err != nil {
			return 0, err
		}

		p.consume(tokRParen)

		return val, nil
	default:
		return 0, fmt.Errorf("unexpected token: %v", p.curr())
	}
}
