// Package expr evaluates small arithmetic expressions used for amounts, such as
// "(300 + 400) - 4%". It supports +, -, *, /, parentheses, a unary minus and a
// calculator-style postfix percent operator.
//
// Percent semantics follow common calculators:
//
//	A + B%  =>  A + A*B/100
//	A - B%  =>  A - A*B/100
//	A * B%  =>  A * (B/100)
//	A / B%  =>  A / (B/100)
//	    B%  =>  B/100
package expr

import (
	"fmt"
	"strconv"
)

// value is an intermediate result. When isPct is true, num holds the raw
// percentage figure (e.g. 4 for "4%") and its meaning depends on context.
type value struct {
	num   float64
	isPct bool
}

type parser struct {
	s   string
	pos int
}

// Eval parses and evaluates an arithmetic expression, returning its value.
func Eval(input string) (float64, error) {
	p := &parser{s: input}
	p.skipSpace()
	if p.pos >= len(p.s) {
		return 0, fmt.Errorf("empty expression")
	}

	v, err := p.parseExpr()
	if err != nil {
		return 0, err
	}

	p.skipSpace()
	if p.pos != len(p.s) {
		return 0, fmt.Errorf("unexpected character %q at position %d", string(p.s[p.pos]), p.pos)
	}
	return resolve(v), nil
}

// resolve collapses a value to a concrete number, dividing standalone
// percentages by 100.
func resolve(v value) float64 {
	if v.isPct {
		return v.num / 100
	}
	return v.num
}

func (p *parser) parseExpr() (value, error) {
	acc, err := p.parseTerm()
	if err != nil {
		return value{}, err
	}
	for {
		p.skipSpace()
		if p.pos >= len(p.s) {
			break
		}
		op := p.s[p.pos]
		if op != '+' && op != '-' {
			break
		}
		p.pos++
		rhs, err := p.parseTerm()
		if err != nil {
			return value{}, err
		}
		acc = combineAdd(acc, op, rhs)
	}
	return acc, nil
}

func combineAdd(a value, op byte, b value) value {
	A := resolve(a)
	if b.isPct {
		delta := A * b.num / 100
		if op == '+' {
			return value{num: A + delta}
		}
		return value{num: A - delta}
	}
	if op == '+' {
		return value{num: A + b.num}
	}
	return value{num: A - b.num}
}

func (p *parser) parseTerm() (value, error) {
	acc, err := p.parseFactor()
	if err != nil {
		return value{}, err
	}
	for {
		p.skipSpace()
		if p.pos >= len(p.s) {
			break
		}
		op := p.s[p.pos]
		if op != '*' && op != '/' {
			break
		}
		p.pos++
		rhs, err := p.parseFactor()
		if err != nil {
			return value{}, err
		}
		acc, err = combineMul(acc, op, rhs)
		if err != nil {
			return value{}, err
		}
	}
	return acc, nil
}

func combineMul(a value, op byte, b value) (value, error) {
	A, B := resolve(a), resolve(b)
	if op == '*' {
		return value{num: A * B}, nil
	}
	if B == 0 {
		return value{}, fmt.Errorf("division by zero")
	}
	return value{num: A / B}, nil
}

func (p *parser) parseFactor() (value, error) {
	p.skipSpace()
	if p.pos < len(p.s) {
		switch p.s[p.pos] {
		case '-':
			p.pos++
			v, err := p.parseFactor()
			if err != nil {
				return value{}, err
			}
			v.num = -v.num
			return v, nil
		case '+':
			p.pos++
			return p.parseFactor()
		}
	}
	return p.parsePrimary()
}

func (p *parser) parsePrimary() (value, error) {
	p.skipSpace()
	if p.pos >= len(p.s) {
		return value{}, fmt.Errorf("unexpected end of expression")
	}

	if p.s[p.pos] == '(' {
		p.pos++
		v, err := p.parseExpr()
		if err != nil {
			return value{}, err
		}
		p.skipSpace()
		if p.pos >= len(p.s) || p.s[p.pos] != ')' {
			return value{}, fmt.Errorf("missing closing parenthesis")
		}
		p.pos++
		out := value{num: resolve(v)}
		if p.consumePercent() {
			out.isPct = true
		}
		return out, nil
	}

	start := p.pos
	for p.pos < len(p.s) && (isDigit(p.s[p.pos]) || p.s[p.pos] == '.') {
		p.pos++
	}
	if p.pos == start {
		return value{}, fmt.Errorf("unexpected character %q at position %d", string(p.s[p.pos]), p.pos)
	}

	n, err := strconv.ParseFloat(p.s[start:p.pos], 64)
	if err != nil {
		return value{}, fmt.Errorf("invalid number %q", p.s[start:p.pos])
	}
	out := value{num: n}
	if p.consumePercent() {
		out.isPct = true
	}
	return out, nil
}

func (p *parser) consumePercent() bool {
	p.skipSpace()
	if p.pos < len(p.s) && p.s[p.pos] == '%' {
		p.pos++
		return true
	}
	return false
}

func (p *parser) skipSpace() {
	for p.pos < len(p.s) && (p.s[p.pos] == ' ' || p.s[p.pos] == '\t') {
		p.pos++
	}
}

func isDigit(b byte) bool { return b >= '0' && b <= '9' }
