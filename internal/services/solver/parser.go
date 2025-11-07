// internal/services/solver/parser.go
package solver

import (
	"errors"
	"math"
	"strconv"
	"strings"
)

// ---------------------- Лёгкий парсер выражений f(x) ----------------------
// Поддерживает:
//   - операции: +, -, *, /, ^   (степень правоассоциативна)
//   - скобки: ( ... )
//   - переменная: x
//   - константы: e, pi
//   - функции: ln, lg, exp, sqrt, sin, cos, tan
// Примеры: "ln(x)+(x+1)^3", "x - cos(x)", "x + lg(x) - 0.5"

type parser struct {
	s string // исходная строка (без пробелов)
	i int    // текущая позиция (байтовый индекс)
}

func newParser(expr string) *parser {
	// убираем пробелы, чтобы меньше ветвлений в peek/consume
	return &parser{s: strings.ReplaceAll(expr, " ", ""), i: 0}
}

func (p *parser) eof() bool {
	return p.i >= len(p.s)
}

func (p *parser) peek() byte {
	if p.eof() {
		return 0
	}
	return p.s[p.i]
}

func (p *parser) consume() byte {
	if p.eof() {
		return 0
	}
	ch := p.s[p.i]
	p.i++
	return ch
}

func (p *parser) consumeIf(ch byte) bool {
	if p.peek() == ch {
		p.i++
		return true
	}
	return false
}

func (p *parser) matchAlpha() string {
	start := p.i
	for !p.eof() {
		c := p.peek()
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') {
			p.i++
		} else {
			break
		}
	}
	return strings.ToLower(p.s[start:p.i])
}

func (p *parser) matchNumber() (float64, bool) {
	start := p.i
	dotSeen := false
	for !p.eof() {
		c := p.peek()
		if c >= '0' && c <= '9' {
			p.i++
			continue
		}
		if c == '.' && !dotSeen {
			dotSeen = true
			p.i++
			continue
		}
		break
	}
	if start == p.i {
		return 0, false
	}
	val, err := strconv.ParseFloat(p.s[start:p.i], 64)
	if err != nil {
		return math.NaN(), true // пусть свалится на NaN при вычислении
	}
	return val, true
}

// -------------------------- Grammar (рекурсивная) -------------------------
// expr = term { ('+' | '-') term }
func (p *parser) parseExpr(x float64) (float64, error) {
	v, err := p.parseTerm(x)
	if err != nil {
		return 0, err
	}
	for {
		switch p.peek() {
		case '+':
			p.consume()
			r, err := p.parseTerm(x)
			if err != nil {
				return 0, err
			}
			v += r
		case '-':
			p.consume()
			r, err := p.parseTerm(x)
			if err != nil {
				return 0, err
			}
			v -= r
		default:
			return v, nil
		}
	}
}

// term = pow { ('*' | '/') pow }
func (p *parser) parseTerm(x float64) (float64, error) {
	v, err := p.parsePow(x)
	if err != nil {
		return 0, err
	}
	for {
		switch p.peek() {
		case '*':
			p.consume()
			r, err := p.parsePow(x)
			if err != nil {
				return 0, err
			}
			v *= r
		case '/':
			p.consume()
			r, err := p.parsePow(x)
			if err != nil {
				return 0, err
			}
			v /= r
		default:
			return v, nil
		}
	}
}

// pow = unary { '^' unary }    // правая ассоциативность
func (p *parser) parsePow(x float64) (float64, error) {
	v, err := p.parseUnary(x)
	if err != nil {
		return 0, err
	}
	for p.peek() == '^' {
		p.consume()
		r, err := p.parseUnary(x)
		if err != nil {
			return 0, err
		}
		v = math.Pow(v, r)
	}
	return v, nil
}

// unary = ('+' | '-') unary | primary
func (p *parser) parseUnary(x float64) (float64, error) {
	switch p.peek() {
	case '+':
		p.consume()
		return p.parseUnary(x)
	case '-':
		p.consume()
		v, err := p.parseUnary(x)
		if err != nil {
			return 0, err
		}
		return -v, nil
	default:
		return p.parsePrimary(x)
	}
}

// primary = number | x | const | func '(' expr ')' | '(' expr ')'
func (p *parser) parsePrimary(x float64) (float64, error) {
	// number
	if (p.peek() >= '0' && p.peek() <= '9') || p.peek() == '.' {
		if v, ok := p.matchNumber(); ok {
			return v, nil
		}
	}

	// identifiers: x, consts, functions
	if (p.peek() >= 'a' && p.peek() <= 'z') || (p.peek() >= 'A' && p.peek() <= 'Z') {
		name := p.matchAlpha()
		switch name {
		case "x":
			return x, nil
		case "e":
			return math.E, nil
		case "pi":
			return math.Pi, nil
		case "ln", "lg", "exp", "sqrt", "sin", "cos", "tan":
			if !p.consumeIf('(') {
				return 0, errors.New("expected '(' after function name")
			}
			arg, err := p.parseExpr(x)
			if err != nil {
				return 0, err
			}
			if !p.consumeIf(')') {
				return 0, errors.New("expected ')'")
			}
			switch name {
			case "ln":
				return math.Log(arg), nil
			case "lg":
				return math.Log10(arg), nil
			case "exp":
				return math.Exp(arg), nil
			case "sqrt":
				return math.Sqrt(arg), nil
			case "sin":
				return math.Sin(arg), nil
			case "cos":
				return math.Cos(arg), nil
			case "tan":
				return math.Tan(arg), nil
			}
		default:
			return 0, errors.New("unknown identifier: " + name)
		}
	}

	// parentheses
	if p.consumeIf('(') {
		v, err := p.parseExpr(x)
		if err != nil {
			return 0, err
		}
		if !p.consumeIf(')') {
			return 0, errors.New("expected ')'")
		}
		return v, nil
	}

	return 0, errors.New("unexpected token")
}

// CompileExpr компилирует строку-выражение в функцию f(x).
func CompileExpr(expr string) (func(float64) float64, error) {
	trim := strings.ReplaceAll(expr, " ", "")
	// Быстрая валидация: попробуем хотя бы распарсить при x=0.
	p := newParser(trim)
	if _, err := p.parseExpr(0); err != nil {
		return nil, err
	}
	if !p.eof() {
		return nil, errors.New("extra trailing input")
	}
	// Возвращаем замыкание: каждый вызов создаёт новый парсер, чтобы подставить текущее x.
	return func(x float64) float64 {
		pp := newParser(trim)
		v, err := pp.parseExpr(x)
		if err != nil || !pp.eof() || math.IsNaN(v) || math.IsInf(v, 0) {
			return math.NaN()
		}
		return v
	}, nil
}

// Численная производная (центральная разность)
func NumDeriv(f func(float64) float64, x float64) float64 {
	h := 1e-6
	return (f(x+h) - f(x-h)) / (2 * h)
}
