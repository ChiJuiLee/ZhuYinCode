// ZhuYinCode - standalone version (same language as the Python compiler).
// Double-click ZhuYinCode.exe for paste mode, or run: ZhuYinCode.exe program.zyc
package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// ───────────────────────── words ─────────────────────────

type wordDef struct{ word, kind, meaning string }

var typeWords = []wordDef{
	{"ㄅㄧㄢˋㄕㄨˋ", "var", "var"}, {"ㄓㄥˇㄕㄨˋ", "int", "int"}, {"ㄒㄧㄠˇㄕㄨˋ", "float", "float"},
	{"ㄗˋㄔㄨㄢˋ", "str", "string"}, {"ㄅㄨˋㄌㄧㄣˊ", "bool", "bool"}, {"ㄌㄧㄝˋㄅㄧㄠˇ", "list", "list"},
	{"ㄗˋㄉㄧㄢˇ", "dict", "dict"}, {"ㄐㄧˊㄏㄜˊ", "set", "set"},
}
var keywordWords = []wordDef{
	{"ㄧㄣˋㄔㄨ", "PRINT", "print"}, {"ㄖㄨˊㄍㄨㄛˇ", "IF", "if"}, {"ㄐㄧㄡˋ", "THEN", "then"},
	{"ㄈㄡˇㄗㄜˊ", "ELSE", "else"}, {"ㄐㄧㄝˊㄕㄨˋ", "END", "end"}, {"ㄉㄤ", "WHILE", "while"},
	{"ㄕˊ", "DO", "do"}, {"ㄘㄨㄥˊ", "FOR", "for"}, {"ㄉㄠˋ", "TO", "to"}, {"ㄓㄣ", "TRUE", "true"},
	{"ㄐㄧㄚˇ", "FALSE", "false"}, {"ㄎㄨㄥ", "NULL", "null"}, {"ㄅㄠㄏㄢˊ", "CONTAINS", "contains"},
}
var opWords = []wordDef{
	{"ㄕㄜˋㄨㄟˊ", "=", "assign"}, {"ㄐㄧㄚ", "+", "plus"}, {"ㄐㄧㄢˇ", "-", "minus"}, {"ㄔㄥˊ", "*", "times"},
	{"ㄔㄨˊ", "/", "divide"}, {"ㄩˊㄕㄨˋ", "%", "mod"}, {"ㄉㄥˇㄩˊ", "==", "equal"},
	{"ㄅㄨˋㄉㄥˇㄩˊ", "!=", "not equal"}, {"ㄉㄚˋㄩˊ", ">", "greater than"}, {"ㄒㄧㄠˇㄩˊ", "<", "less than"},
	{"ㄉㄚˋㄩˊㄉㄥˇㄩˊ", ">=", "greater or equal"}, {"ㄒㄧㄠˇㄩˊㄉㄥˇㄩˊ", "<=", "less or equal"},
	{"ㄈㄨˋ", "-", "negative"},
}
var builtinWords = []wordDef{
	{"ㄔㄤˊㄉㄨˋ", "", "length"}, {"ㄐㄧㄚㄖㄨˋ", "", "append"}, {"ㄕㄢㄔㄨˊ", "", "delete"},
	{"ㄐㄧㄢˋ", "", "keys"}, {"ㄓˊ", "", "values"}, {"ㄆㄞˊㄒㄩˋ", "", "sort"}, {"ㄗㄨㄥˇㄏㄜˊ", "", "sum"},
	{"ㄗㄨㄟˋㄉㄚˋ", "", "max"}, {"ㄗㄨㄟˋㄒㄧㄠˇ", "", "min"},
}

const (
	commentLine  = "ㄓㄨˋ"
	commentOpen  = "ㄓㄨˋㄎㄞ"
	commentClose = "ㄓㄨˋㄍㄨㄢ"
	toneMarks    = "ˊˇˋ˙ˉ"
)

var (
	meaning      = map[string]string{}
	meaningOrder []string
	typeOf       = map[string]string{}
	keywordOf    = map[string]string{}
	opOf         = map[string]string{}
	builtinEN    = map[string]string{}
)

func init() {
	for _, t := range [][]wordDef{typeWords, keywordWords, opWords, builtinWords} {
		for _, w := range t {
			meaning[w.word] = w.meaning
			meaningOrder = append(meaningOrder, w.word)
		}
	}
	for _, w := range typeWords {
		typeOf[w.word] = w.kind
	}
	for _, w := range keywordWords {
		keywordOf[w.word] = w.kind
	}
	for _, w := range opWords {
		opOf[w.word] = w.kind
	}
	for _, w := range builtinWords {
		builtinEN[w.word] = w.meaning
	}
}

func stripTones(s string) string {
	var b strings.Builder
	for _, r := range s {
		if !strings.ContainsRune(toneMarks, r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func wordName(w string) string {
	if m, ok := meaning[w]; ok {
		return w + " (" + m + ")"
	}
	return `"` + w + `"`
}

func suggest(word string) string {
	base := stripTones(word)
	for _, w := range meaningOrder {
		if w != word && stripTones(w) == base {
			return ". Did you mean " + wordName(w) + "? Check the tone!"
		}
	}
	return ""
}

// ───────────────────────── errors ─────────────────────────

type ZyError struct {
	Kind, Msg string
	Line      int
}

func fail(kind string, line int, format string, a ...interface{}) {
	panic(&ZyError{kind, fmt.Sprintf(format, a...), line})
}
func lexErr(line int, f string, a ...interface{})   { fail("Lexical Error", line, f, a...) }
func parseErr(line int, f string, a ...interface{}) { fail("Syntax Error", line, f, a...) }
func runErr(line int, f string, a ...interface{})   { fail("Runtime Error", line, f, a...) }

func formatError(e *ZyError, lines []string) string {
	loc := ""
	if e.Line > 0 {
		loc = fmt.Sprintf(" (line %d)", e.Line)
	}
	text := fmt.Sprintf("✘ %s%s: %s", e.Kind, loc, e.Msg)
	if e.Line >= 1 && e.Line <= len(lines) {
		text += fmt.Sprintf("\n    %d | %s", e.Line, strings.TrimSpace(lines[e.Line-1]))
	}
	return text
}

// ───────────────────────── stage 1: lexer ─────────────────────────

type Token struct {
	Type  string
	Value interface{}
	Text  string
	Line  int
}

var fullwidth = map[rune]rune{'（': '(', '）': ')', '［': '[', '］': ']', '｛': '{', '｝': '}', '，': ',',
	'：': ':', '＝': '=', '＋': '+', '－': '-', '＊': '*', '／': '/', '％': '%', '＜': '<', '＞': '>',
	'＃': '#', '\u3000': ' '}

func isZhuyin(r rune) bool {
	return (r >= 0x3105 && r < 0x3130) || strings.ContainsRune(toneMarks, r)
}

func tokenize(srcStr string) []Token {
	src := []rune(srcStr)
	n := len(src)
	var toks []Token
	line, depth := 1, 0
	ch := func(k int) rune {
		c := src[k]
		if c >= 0xFF10 && c <= 0xFF19 {
			return '0' + (c - 0xFF10)
		}
		if m, ok := fullwidth[c]; ok {
			return m
		}
		return c
	}
	add := func(t string, v interface{}, text string) { toks = append(toks, Token{t, v, text, line}) }
	isDigit := func(r rune) bool { return r >= '0' && r <= '9' }
	i := 0
	for i < n {
		c := ch(i)
		switch {
		case c == '\n':
			if depth == 0 && len(toks) > 0 && toks[len(toks)-1].Type != "NEWLINE" {
				add("NEWLINE", nil, "↵")
			}
			i++
			line++
		case c == ' ' || c == '\t' || c == '\r' || c == '\ufeff':
			i++
		case c == '#':
			for i < n && src[i] != '\n' {
				i++
			}
		case isDigit(c):
			j := i
			for j < n && isDigit(ch(j)) {
				j++
			}
			isFloat := false
			if j+1 < n && ch(j) == '.' && isDigit(ch(j+1)) {
				isFloat = true
				j++
				for j < n && isDigit(ch(j)) {
					j++
				}
			}
			var b strings.Builder
			for k := i; k < j; k++ {
				b.WriteRune(ch(k))
			}
			text := b.String()
			if isFloat {
				f, _ := strconv.ParseFloat(text, 64)
				add("NUMBER", f, text)
			} else {
				v, _ := strconv.ParseInt(text, 10, 64)
				add("NUMBER", v, text)
			}
			i = j
		case c == '"' || c == '「':
			closeR := '"'
			if c == '「' {
				closeR = '」'
			}
			j := i + 1
			for j < n && src[j] != closeR && src[j] != '\n' {
				j++
			}
			if j >= n || src[j] == '\n' {
				lexErr(line, "string is missing its closing %c", closeR)
			}
			add("STRING", string(src[i+1:j]), string(src[i+1:j]))
			i = j + 1
		case isZhuyin(src[i]):
			j := i
			for j < n && isZhuyin(src[j]) {
				j++
			}
			word := strings.ReplaceAll(string(src[i:j]), "ˉ", "")
			if word == commentOpen {
				rest := string(src[j:])
				end := strings.Index(rest, commentClose)
				if end == -1 {
					lexErr(line, "block comment %s is missing %s", commentOpen, commentClose)
				}
				endRunes := j + len([]rune(rest[:end]))
				line += strings.Count(string(src[i:endRunes]), "\n")
				i = endRunes + len([]rune(commentClose))
				continue
			}
			if strings.HasPrefix(word, commentLine) {
				for i < n && src[i] != '\n' {
					i++
				}
				continue
			}
			if _, ok := typeOf[word]; ok {
				add("TYPE", word, word)
			} else if k, ok := keywordOf[word]; ok {
				add(k, word, word)
			} else if o, ok := opOf[word]; ok {
				add(o, word, word)
			} else {
				add("IDENT", word, word)
			}
			i = j
		case unicode.IsLetter(c) || c == '_':
			j := i
			for j < n && !isZhuyin(src[j]) && (unicode.IsLetter(src[j]) || unicode.IsDigit(src[j]) || unicode.IsNumber(src[j]) || src[j] == '_') {
				j++
			}
			add("IDENT", string(src[i:j]), string(src[i:j]))
			i = j
		default:
			if i+1 < n {
				two := string([]rune{c, ch(i + 1)})
				if two == "==" || two == "!=" || two == "<=" || two == ">=" {
					add(two, two, two)
					i += 2
					continue
				}
			}
			if strings.ContainsRune("+-*/%<>=()[]{},:", c) {
				if strings.ContainsRune("([{", c) {
					depth++
				} else if strings.ContainsRune(")]}", c) && depth > 0 {
					depth--
				}
				add(string(c), string(c), string(c))
				i++
			} else {
				lexErr(line, "unknown character \"%c\"", src[i])
			}
		}
	}
	if len(toks) > 0 && toks[len(toks)-1].Type != "NEWLINE" {
		add("NEWLINE", nil, "↵")
	}
	add("EOF", nil, "")
	return toks
}

// ───────────────────────── stage 2: parser ─────────────────────────

type Node struct {
	Kind        string
	Line        int
	S, T        string
	V           interface{}
	A, B        *Node
	List        []*Node
	Body, Else  []*Node
	Keys, Vals  []*Node
}

var names = map[string]string{"END": "ㄐㄧㄝˊㄕㄨˋ (end)", "THEN": "ㄐㄧㄡˋ (then)", "DO": "ㄕˊ (do)",
	"TO": "ㄉㄠˋ (to)", "=": "ㄕㄜˋㄨㄟˊ (assign)", "IDENT": "a name", ")": `")"`, "]": `"]"`, "}": `"}"`, ":": `":"`}

func describe(t Token) string {
	if t.Type == "EOF" {
		return "end of file"
	}
	if t.Type == "NEWLINE" {
		return "end of line"
	}
	if _, ok := meaning[t.Text]; ok {
		return wordName(t.Text)
	}
	return `"` + t.Text + `"`
}

type Parser struct {
	toks []Token
	pos  int
}

func (p *Parser) peek() Token { return p.toks[p.pos] }
func (p *Parser) check(types ...string) bool {
	for _, t := range types {
		if p.peek().Type == t {
			return true
		}
	}
	return false
}
func (p *Parser) advance() Token {
	t := p.peek()
	if p.pos < len(p.toks)-1 {
		p.pos++
	}
	return t
}
func (p *Parser) expect(t string) Token {
	if p.check(t) {
		return p.advance()
	}
	name, ok := names[t]
	if !ok {
		name = t
	}
	parseErr(p.peek().Line, "expected %s but found %s", name, describe(p.peek()))
	return Token{}
}
func (p *Parser) skipNewlines() {
	for p.check("NEWLINE") {
		p.advance()
	}
}

func (p *Parser) parse() []*Node {
	p.skipNewlines()
	var body []*Node
	for !p.check("EOF") {
		s := p.statement()
		body = append(body, s)
		p.endOfStatement(s)
	}
	return body
}

func (p *Parser) endOfStatement(s *Node) {
	if p.check("EOF") {
		return
	}
	if !p.check("NEWLINE") {
		t := p.peek()
		if s.Kind == "expr" && s.A.Kind == "name" {
			parseErr(s.Line, "unknown word \"%s\"%s", s.A.S, suggest(s.A.S))
		}
		parseErr(t.Line, "only one statement per line, unexpected %s", describe(t))
	}
	p.skipNewlines()
}

func (p *Parser) block(opener Token, enders ...string) []*Node {
	p.skipNewlines()
	var body []*Node
	for !p.check(enders...) {
		if p.check("EOF") {
			parseErr(opener.Line, "%s on line %d is missing its ㄐㄧㄝˊㄕㄨˋ (end)", wordName(opener.Text), opener.Line)
		}
		s := p.statement()
		body = append(body, s)
		p.endOfStatement(s)
	}
	return body
}

func (p *Parser) statement() *Node {
	t := p.peek()
	switch t.Type {
	case "TYPE":
		p.advance()
		name := p.expect("IDENT").Text
		n := &Node{Kind: "declare", Line: t.Line, T: typeOf[t.Text], S: name}
		if p.check("=") {
			p.advance()
			n.A = p.expression()
		}
		return n
	case "PRINT":
		p.advance()
		n := &Node{Kind: "print", Line: t.Line, List: []*Node{p.expression()}}
		for p.check(",") {
			p.advance()
			n.List = append(n.List, p.expression())
		}
		return n
	case "IF":
		p.advance()
		n := &Node{Kind: "if", Line: t.Line, A: p.expression()}
		p.expect("THEN")
		n.Body = p.block(t, "ELSE", "END")
		if p.check("ELSE") {
			p.advance()
			n.Else = p.block(t, "END")
		}
		p.expect("END")
		return n
	case "WHILE":
		p.advance()
		n := &Node{Kind: "while", Line: t.Line, A: p.expression()}
		p.expect("DO")
		n.Body = p.block(t, "END")
		p.expect("END")
		return n
	case "FOR":
		p.advance()
		n := &Node{Kind: "for", Line: t.Line, S: p.expect("IDENT").Text}
		p.expect("=")
		n.A = p.expression()
		p.expect("TO")
		n.B = p.expression()
		n.Body = p.block(t, "END")
		p.expect("END")
		return n
	case "END", "ELSE", "THEN", "DO", "TO":
		parseErr(t.Line, "unexpected %s", describe(t))
	}
	e := p.expression()
	if p.check("=") {
		p.advance()
		if e.Kind != "name" && e.Kind != "index" {
			parseErr(t.Line, "only a variable, list[i] or dict[key] can be assigned")
		}
		return &Node{Kind: "assign", Line: t.Line, A: e, B: p.expression()}
	}
	return &Node{Kind: "expr", Line: t.Line, A: e}
}

func (p *Parser) expression() *Node {
	left := p.additive()
	for p.check("==", "!=", "<", ">", "<=", ">=", "CONTAINS") {
		op := p.advance()
		left = &Node{Kind: "binop", Line: op.Line, S: op.Type, A: left, B: p.additive()}
	}
	return left
}
func (p *Parser) additive() *Node {
	left := p.term()
	for p.check("+", "-") {
		op := p.advance()
		left = &Node{Kind: "binop", Line: op.Line, S: op.Type, A: left, B: p.term()}
	}
	return left
}
func (p *Parser) term() *Node {
	left := p.unary()
	for p.check("*", "/", "%") {
		op := p.advance()
		left = &Node{Kind: "binop", Line: op.Line, S: op.Type, A: left, B: p.unary()}
	}
	return left
}
func (p *Parser) unary() *Node {
	if p.check("-") {
		op := p.advance()
		return &Node{Kind: "neg", Line: op.Line, A: p.unary()}
	}
	return p.postfix()
}
func (p *Parser) postfix() *Node {
	n := p.primary()
	for {
		if p.check("[") {
			t := p.advance()
			idx := p.expression()
			p.expect("]")
			n = &Node{Kind: "index", Line: t.Line, A: n, B: idx}
		} else if p.check("(") && n.Kind == "name" {
			t := p.advance()
			n = &Node{Kind: "call", Line: t.Line, S: n.S, List: p.items(")")}
		} else {
			return n
		}
	}
}
func (p *Parser) items(closer string) []*Node {
	var out []*Node
	for !p.check(closer) {
		out = append(out, p.expression())
		if !p.check(",") {
			break
		}
		p.advance()
	}
	p.expect(closer)
	return out
}
func (p *Parser) primary() *Node {
	t := p.advance()
	switch t.Type {
	case "NUMBER", "STRING":
		return &Node{Kind: "value", Line: t.Line, V: t.Value}
	case "TRUE":
		return &Node{Kind: "value", Line: t.Line, V: true}
	case "FALSE":
		return &Node{Kind: "value", Line: t.Line, V: false}
	case "NULL":
		return &Node{Kind: "value", Line: t.Line, V: nil}
	case "IDENT":
		return &Node{Kind: "name", Line: t.Line, S: t.Text}
	case "(":
		e := p.expression()
		p.expect(")")
		return e
	case "[":
		return &Node{Kind: "list", Line: t.Line, List: p.items("]")}
	case "{":
		if p.check("}") {
			p.advance()
			return &Node{Kind: "dict", Line: t.Line}
		}
		first := p.expression()
		if !p.check(":") {
			items := []*Node{first}
			for p.check(",") {
				p.advance()
				if p.check("}") {
					break
				}
				items = append(items, p.expression())
			}
			p.expect("}")
			return &Node{Kind: "set", Line: t.Line, List: items}
		}
		n := &Node{Kind: "dict", Line: t.Line}
		key := first
		for {
			p.expect(":")
			n.Keys = append(n.Keys, key)
			n.Vals = append(n.Vals, p.expression())
			if !p.check(",") {
				break
			}
			p.advance()
			if p.check("}") {
				break
			}
			key = p.expression()
		}
		p.expect("}")
		return n
	}
	parseErr(t.Line, "expected a value but found %s", describe(t))
	return nil
}

// ───────────────────────── values ─────────────────────────

type List struct{ items []interface{} }
type Dict struct {
	order []string
	keys  map[string]interface{}
	vals  map[string]interface{}
}
type Set struct{ items map[string]interface{} }

func newDict() *Dict { return &Dict{keys: map[string]interface{}{}, vals: map[string]interface{}{}} }
func newSet() *Set   { return &Set{items: map[string]interface{}{}} }

func (d *Dict) set(k interface{}, v interface{}, line int) {
	h := hashKey(k, line)
	if _, ok := d.keys[h]; !ok {
		d.order = append(d.order, h)
		d.keys[h] = k
	}
	d.vals[h] = v
}

func hashKey(v interface{}, line int) string {
	h, ok := tryHash(v)
	if !ok {
		runErr(line, "a set can only hold numbers, strings and booleans")
	}
	return h
}

func tryHash(v interface{}) (string, bool) {
	switch x := v.(type) {
	case nil:
		return "null", true
	case bool:
		if x {
			return "n:1", true
		}
		return "n:0", true
	case int64:
		return "n:" + strconv.FormatInt(x, 10), true
	case float64:
		if x == math.Trunc(x) && math.Abs(x) < 1e18 {
			return "n:" + strconv.FormatInt(int64(x), 10), true
		}
		return "f:" + strconv.FormatFloat(x, 'g', -1, 64), true
	case string:
		return "s:" + x, true
	}
	return "", false
}

func isNum(v interface{}) bool {
	switch v.(type) {
	case int64, float64:
		return true
	}
	return false
}

func numVal(v interface{}) (float64, bool) {
	switch x := v.(type) {
	case int64:
		return float64(x), true
	case float64:
		return x, true
	case bool:
		if x {
			return 1, true
		}
		return 0, true
	}
	return 0, false
}

func fmtFloat(f float64) string {
	r, _ := strconv.ParseFloat(strconv.FormatFloat(f, 'f', 10, 64), 64)
	if math.IsInf(r, 0) || math.IsNaN(r) {
		return strconv.FormatFloat(r, 'g', -1, 64)
	}
	a := math.Abs(r)
	if a != 0 && (a < 1e-4 || a >= 1e16) {
		s := strconv.FormatFloat(r, 'e', -1, 64)
		mant, exp, _ := strings.Cut(s, "e")
		sign := exp[0]
		exp = strings.TrimLeft(exp[1:], "0")
		if len(exp) < 2 {
			exp = strings.Repeat("0", 2-len(exp)) + exp
		}
		return mant + "e" + string(sign) + exp
	}
	s := strconv.FormatFloat(r, 'f', -1, 64)
	if !strings.Contains(s, ".") {
		s += ".0"
	}
	return s
}

func toStr(v interface{}, nested bool) string {
	switch x := v.(type) {
	case nil:
		return "null"
	case bool:
		if x {
			return "true"
		}
		return "false"
	case int64:
		return strconv.FormatInt(x, 10)
	case float64:
		return fmtFloat(x)
	case string:
		if nested {
			return `"` + x + `"`
		}
		return x
	case *List:
		parts := make([]string, len(x.items))
		for i, it := range x.items {
			parts[i] = toStr(it, true)
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case *Dict:
		parts := make([]string, len(x.order))
		for i, h := range x.order {
			parts[i] = toStr(x.keys[h], true) + ": " + toStr(x.vals[h], true)
		}
		return "{" + strings.Join(parts, ", ") + "}"
	case *Set:
		if len(x.items) == 0 {
			return "set()"
		}
		items := setItems(x)
		if !sortValues(items) {
			sort.SliceStable(items, func(i, j int) bool { return toStr(items[i], false) < toStr(items[j], false) })
		}
		parts := make([]string, len(items))
		for i, it := range items {
			parts[i] = toStr(it, true)
		}
		return "{" + strings.Join(parts, ", ") + "}"
	}
	return fmt.Sprint(v)
}

func setItems(s *Set) []interface{} {
	keys := make([]string, 0, len(s.items))
	for k := range s.items {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]interface{}, len(keys))
	for i, k := range keys {
		out[i] = s.items[k]
	}
	return out
}

// sortValues sorts numbers or strings in place; false if the types are mixed.
func sortValues(items []interface{}) bool {
	allNum, allStr := true, true
	for _, it := range items {
		if _, ok := numVal(it); !ok {
			allNum = false
		}
		if _, ok := it.(string); !ok {
			allStr = false
		}
	}
	if allNum {
		sort.SliceStable(items, func(i, j int) bool { a, _ := numVal(items[i]); b, _ := numVal(items[j]); return a < b })
		return true
	}
	if allStr {
		sort.SliceStable(items, func(i, j int) bool { return items[i].(string) < items[j].(string) })
		return true
	}
	return len(items) == 0
}

func truthy(v interface{}) bool {
	switch x := v.(type) {
	case nil:
		return false
	case bool:
		return x
	case int64:
		return x != 0
	case float64:
		return x != 0
	case string:
		return x != ""
	case *List:
		return len(x.items) > 0
	case *Dict:
		return len(x.order) > 0
	case *Set:
		return len(x.items) > 0
	}
	return true
}

func equal(a, b interface{}) bool {
	if x, ok := numVal(a); ok {
		if y, ok2 := numVal(b); ok2 {
			return x == y
		}
		return false
	}
	switch x := a.(type) {
	case nil:
		return b == nil
	case string:
		y, ok := b.(string)
		return ok && x == y
	case *List:
		y, ok := b.(*List)
		if !ok || len(x.items) != len(y.items) {
			return false
		}
		for i := range x.items {
			if !equal(x.items[i], y.items[i]) {
				return false
			}
		}
		return true
	case *Dict:
		y, ok := b.(*Dict)
		if !ok || len(x.order) != len(y.order) {
			return false
		}
		for _, h := range x.order {
			v, ok := y.vals[h]
			if !ok || !equal(x.vals[h], v) {
				return false
			}
		}
		return true
	case *Set:
		y, ok := b.(*Set)
		if !ok || len(x.items) != len(y.items) {
			return false
		}
		for h := range x.items {
			if _, ok := y.items[h]; !ok {
				return false
			}
		}
		return true
	}
	return false
}

// ───────────────────────── stage 3: interpreter ─────────────────────────

type Interp struct {
	vars map[string]interface{}
	out  func(string)
}

func (in *Interp) runBlock(stmts []*Node) {
	for _, s := range stmts {
		in.runStmt(s)
	}
}

func (in *Interp) runStmt(s *Node) {
	switch s.Kind {
	case "declare":
		if s.A != nil {
			v := in.eval(s.A)
			if l, ok := v.(*List); ok && s.T == "set" {
				v = in.makeSet(l.items, s.Line)
			}
			in.vars[s.S] = v
		} else {
			switch s.T {
			case "list":
				in.vars[s.S] = &List{}
			case "dict":
				in.vars[s.S] = newDict()
			case "set":
				in.vars[s.S] = newSet()
			case "int":
				in.vars[s.S] = int64(0)
			case "float":
				in.vars[s.S] = 0.0
			case "str":
				in.vars[s.S] = ""
			case "bool":
				in.vars[s.S] = false
			default:
				in.vars[s.S] = nil
			}
		}
	case "assign":
		v := in.eval(s.B)
		if s.A.Kind == "name" {
			in.lookup(s.A.S, s.Line)
			in.vars[s.A.S] = v
		} else {
			box, key := in.eval(s.A.A), in.eval(s.A.B)
			switch b := box.(type) {
			case *List:
				i := in.checkIndex(len(b.items), key, s.Line)
				b.items[i] = v
			case *Dict:
				b.set(key, v, s.Line)
			default:
				runErr(s.Line, "only a list or dict can be changed with [ ]")
			}
		}
	case "print":
		parts := make([]string, len(s.List))
		for i, a := range s.List {
			parts[i] = toStr(in.eval(a), false)
		}
		in.out(strings.Join(parts, " "))
	case "if":
		if truthy(in.eval(s.A)) {
			in.runBlock(s.Body)
		} else {
			in.runBlock(s.Else)
		}
	case "while":
		for truthy(in.eval(s.A)) {
			in.runBlock(s.Body)
		}
	case "for":
		i, stop := in.eval(s.A), in.eval(s.B)
		for {
			c, ok := compare(i, stop)
			if !ok {
				runErr(s.Line, "cannot compare %s and %s", toStr(i, true), toStr(stop, true))
			}
			if c > 0 {
				break
			}
			in.vars[s.S] = i
			in.runBlock(s.Body)
			i = in.arith("+", i, int64(1), s.Line)
		}
	case "expr":
		in.eval(s.A)
	}
}

func (in *Interp) makeSet(items []interface{}, line int) *Set {
	st := newSet()
	for _, it := range items {
		st.items[hashKey(it, line)] = it
	}
	return st
}

func (in *Interp) lookup(name string, line int) interface{} {
	v, ok := in.vars[name]
	if !ok {
		hint := suggest(name)
		if hint == "" {
			hint = " (declare it first, e.g. ㄓㄥˇㄕㄨˋ x ㄕㄜˋㄨㄟˊ 0)"
		}
		runErr(line, "variable \"%s\" is not declared%s", name, hint)
	}
	return v
}

func (in *Interp) eval(e *Node) interface{} {
	switch e.Kind {
	case "value":
		return e.V
	case "name":
		return in.lookup(e.S, e.Line)
	case "list":
		l := &List{}
		for _, x := range e.List {
			l.items = append(l.items, in.eval(x))
		}
		return l
	case "dict":
		d := newDict()
		for i := range e.Keys {
			d.set(in.eval(e.Keys[i]), in.eval(e.Vals[i]), e.Line)
		}
		return d
	case "set":
		var items []interface{}
		for _, x := range e.List {
			items = append(items, in.eval(x))
		}
		return in.makeSet(items, e.Line)
	case "neg":
		v := in.eval(e.A)
		switch x := v.(type) {
		case int64:
			return -x
		case float64:
			return -x
		}
		runErr(e.Line, "ㄈㄨˋ (negative) only works on numbers")
	case "index":
		return in.getIndex(in.eval(e.A), in.eval(e.B), e.Line)
	case "call":
		args := make([]interface{}, len(e.List))
		for i, a := range e.List {
			args[i] = in.eval(a)
		}
		return in.call(e.S, args, e.Line)
	case "binop":
		return in.binop(e.S, in.eval(e.A), in.eval(e.B), e.Line)
	}
	return nil
}

func compare(a, b interface{}) (int, bool) {
	if x, ok := numVal(a); ok {
		if y, ok2 := numVal(b); ok2 {
			switch {
			case x < y:
				return -1, true
			case x > y:
				return 1, true
			}
			return 0, true
		}
	}
	if x, ok := a.(string); ok {
		if y, ok2 := b.(string); ok2 {
			return strings.Compare(x, y), true
		}
	}
	return 0, false
}

func pyModInt(a, b int64) int64 {
	r := a % b
	if r != 0 && (r < 0) != (b < 0) {
		r += b
	}
	return r
}

func pyModFloat(a, b float64) float64 {
	r := math.Mod(a, b)
	if r != 0 && (r < 0) != (b < 0) {
		r += b
	}
	return r
}

func (in *Interp) arith(op string, a, b interface{}, line int) interface{} {
	if !isNum(a) || !isNum(b) {
		runErr(line, "cannot use %s on %s and %s", op, toStr(a, true), toStr(b, true))
	}
	ai, aInt := a.(int64)
	bi, bInt := b.(int64)
	if aInt && bInt {
		switch op {
		case "+":
			return ai + bi
		case "-":
			return ai - bi
		case "*":
			return ai * bi
		}
		if bi == 0 {
			runErr(line, "division by zero")
		}
		if op == "%" {
			return pyModInt(ai, bi)
		}
		if pyModInt(ai, bi) == 0 {
			return ai / bi
		}
		return float64(ai) / float64(bi)
	}
	x, _ := numVal(a)
	y, _ := numVal(b)
	switch op {
	case "+":
		return x + y
	case "-":
		return x - y
	case "*":
		return x * y
	}
	if y == 0 {
		runErr(line, "division by zero")
	}
	if op == "%" {
		return pyModFloat(x, y)
	}
	return x / y
}

func (in *Interp) binop(op string, a, b interface{}, line int) interface{} {
	_, aStr := a.(string)
	_, bStr := b.(string)
	if op == "+" && (aStr || bStr) {
		return toStr(a, false) + toStr(b, false)
	}
	sa, aSet := a.(*Set)
	sb, bSet := b.(*Set)
	if aSet && bSet && (op == "+" || op == "-" || op == "*") {
		out := newSet()
		switch op {
		case "+":
			for k, v := range sa.items {
				out.items[k] = v
			}
			for k, v := range sb.items {
				out.items[k] = v
			}
		case "-":
			for k, v := range sa.items {
				if _, ok := sb.items[k]; !ok {
					out.items[k] = v
				}
			}
		case "*":
			for k, v := range sa.items {
				if _, ok := sb.items[k]; ok {
					out.items[k] = v
				}
			}
		}
		return out
	}
	switch op {
	case "+", "-", "*", "/", "%":
		return in.arith(op, a, b, line)
	case "==":
		return equal(a, b)
	case "!=":
		return !equal(a, b)
	case "CONTAINS":
		switch box := a.(type) {
		case *List:
			for _, it := range box.items {
				if equal(it, b) {
					return true
				}
			}
			return false
		case *Dict:
			h, ok := tryHash(b)
			_, found := box.keys[h]
			return ok && found
		case *Set:
			h, ok := tryHash(b)
			_, found := box.items[h]
			return ok && found
		case string:
			if bs, ok := b.(string); ok {
				return strings.Contains(box, bs)
			}
		}
		runErr(line, "cannot use ㄅㄠㄏㄢˊ (contains) on %s", toStr(a, true))
	}
	c, ok := compare(a, b)
	if !ok {
		runErr(line, "cannot compare %s and %s", toStr(a, true), toStr(b, true))
	}
	switch op {
	case "<":
		return c < 0
	case ">":
		return c > 0
	case "<=":
		return c <= 0
	}
	return c >= 0
}

func (in *Interp) checkIndex(length int, key interface{}, line int) int {
	var i int64
	switch k := key.(type) {
	case int64:
		i = k
	case bool:
		if k {
			i = 1
		}
	default:
		runErr(line, "index %s out of range (length is %d)", toStr(key, true), length)
	}
	if i < -int64(length) || i >= int64(length) {
		runErr(line, "index %s out of range (length is %d)", toStr(key, true), length)
	}
	if i < 0 {
		i += int64(length)
	}
	return int(i)
}

func (in *Interp) getIndex(box, key interface{}, line int) interface{} {
	switch b := box.(type) {
	case *List:
		return b.items[in.checkIndex(len(b.items), key, line)]
	case string:
		r := []rune(b)
		return string(r[in.checkIndex(len(r), key, line)])
	case *Dict:
		h, ok := tryHash(key)
		if v, found := b.vals[h]; ok && found {
			return v
		}
		runErr(line, "key %s not found in dict", toStr(key, true))
	}
	runErr(line, "cannot use [ ] on %s", toStr(box, true))
	return nil
}

func iterValues(x interface{}) ([]interface{}, bool) {
	switch v := x.(type) {
	case *List:
		return append([]interface{}{}, v.items...), true
	case *Set:
		return setItems(v), true
	case *Dict:
		out := []interface{}{}
		for _, h := range v.order {
			out = append(out, v.keys[h])
		}
		return out, true
	case string:
		out := []interface{}{}
		for _, r := range v {
			out = append(out, string(r))
		}
		return out, true
	}
	return nil, false
}

func (in *Interp) call(name string, args []interface{}, line int) interface{} {
	en, ok := builtinEN[name]
	if !ok {
		runErr(line, "no function named \"%s\"%s", name, suggest(name))
	}
	need := 1
	if en == "append" || en == "delete" {
		need = 2
	}
	if len(args) != need {
		runErr(line, "%s takes %d argument(s) but got %d", wordName(name), need, len(args))
	}
	x := args[0]
	bad := func() { runErr(line, "%s cannot be used on %s", wordName(name), toStr(x, true)) }
	switch en {
	case "length":
		switch v := x.(type) {
		case string:
			return int64(len([]rune(v)))
		case *List:
			return int64(len(v.items))
		case *Dict:
			return int64(len(v.order))
		case *Set:
			return int64(len(v.items))
		}
	case "append":
		switch v := x.(type) {
		case *List:
			v.items = append(v.items, args[1])
			return nil
		case *Set:
			h, ok := tryHash(args[1])
			if ok {
				v.items[h] = args[1]
				return nil
			}
		}
	case "delete":
		switch v := x.(type) {
		case *Set:
			h, ok := tryHash(args[1])
			if _, found := v.items[h]; !ok || !found {
				runErr(line, "%s is not in the set", toStr(args[1], true))
			}
			delete(v.items, h)
			return nil
		case *Dict:
			h, ok := tryHash(args[1])
			if _, found := v.keys[h]; ok && found {
				delete(v.keys, h)
				delete(v.vals, h)
				for i, k := range v.order {
					if k == h {
						v.order = append(v.order[:i], v.order[i+1:]...)
						break
					}
				}
				return nil
			}
		case *List:
			if k, ok := args[1].(int64); ok && k >= -int64(len(v.items)) && k < int64(len(v.items)) {
				if k < 0 {
					k += int64(len(v.items))
				}
				v.items = append(v.items[:k], v.items[k+1:]...)
				return nil
			}
		}
	case "keys", "values":
		if d, ok := x.(*Dict); ok {
			l := &List{}
			for _, h := range d.order {
				if en == "keys" {
					l.items = append(l.items, d.keys[h])
				} else {
					l.items = append(l.items, d.vals[h])
				}
			}
			return l
		}
	case "sort":
		if items, ok := iterValues(x); ok && sortValues(items) {
			return &List{items: items}
		}
	case "sum", "max", "min":
		items, ok := iterValues(x)
		if !ok {
			break
		}
		if en == "sum" {
			var total interface{} = int64(0)
			for _, it := range items {
				if b, isB := it.(bool); isB {
					if b {
						it = int64(1)
					} else {
						it = int64(0)
					}
				}
				if !isNum(it) {
					bad()
				}
				total = in.arith("+", total, it, line)
			}
			return total
		}
		if len(items) == 0 || !sortValues(items) {
			break
		}
		if en == "max" {
			return items[len(items)-1]
		}
		return items[0]
	}
	bad()
	return nil
}

// ───────────────────────── driver ─────────────────────────

func runSource(source string, out func(string)) (err *ZyError) {
	defer func() {
		if r := recover(); r != nil {
			if ze, ok := r.(*ZyError); ok {
				err = ze
				return
			}
			panic(r)
		}
	}()
	toks := tokenize(source)
	prog := (&Parser{toks: toks}).parse()
	(&Interp{vars: map[string]interface{}{}, out: out}).runBlock(prog)
	return nil
}

func runAndReport(source, prefix string) int {
	err := runSource(source, func(s string) {
		for _, l := range strings.Split(s, "\n") {
			fmt.Println(prefix + l)
		}
	})
	if err == nil {
		return 0
	}
	msg := formatError(err, strings.Split(strings.ReplaceAll(source, "\r\n", "\n"), "\n"))
	if prefix != "" {
		for _, l := range strings.Split(msg, "\n") {
			fmt.Println(prefix + l)
		}
	} else {
		fmt.Fprintln(os.Stderr, msg)
	}
	return 1
}

// scanAnyLines splits on \r\n, \n or a lone \r (Windows Terminal pastes with \r).
func scanAnyLines(data []byte, atEOF bool) (int, []byte, error) {
	for i, c := range data {
		if c == '\n' {
			return i + 1, data[:i], nil
		}
		if c == '\r' {
			if i+1 < len(data) && data[i+1] == '\n' {
				return i + 2, data[:i], nil
			}
			return i + 1, data[:i], nil
		}
	}
	if atEOF && len(data) > 0 {
		return len(data), data, nil
	}
	return 0, nil, nil
}

func pasteMode() int {
	fmt.Println("ZhuYinCode paste mode")
	fmt.Println("Paste your code, then type RUN on a new line and press Enter. Type EXIT to quit.")
	fmt.Println()
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	sc.Split(scanAnyLines)
	for {
		var lines []string
		fmt.Println("【Input Code】")
		for {
			if !sc.Scan() {
				if len(lines) > 0 {
					fmt.Println("\n【Output】")
					runAndReport(strings.Join(lines, "\n"), ">> ")
				}
				return 0
			}
			line := strings.TrimRight(sc.Text(), "\r")
			cmd := strings.ToUpper(strings.TrimSpace(line))
			if cmd == "EXIT" {
				return 0
			}
			if cmd == "RUN" {
				break
			}
			if len(lines) > 0 || strings.TrimSpace(line) != "" {
				lines = append(lines, line)
			}
		}
		fmt.Println("\n【Output】")
		runAndReport(strings.Join(lines, "\n"), ">> ")
		fmt.Println()
	}
}

func main() {
	if len(os.Args) == 1 {
		os.Exit(pasteMode())
	}
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, "cannot open", os.Args[1])
		os.Exit(1)
	}
	src := strings.TrimPrefix(string(data), "\ufeff")
	src = strings.ReplaceAll(src, "\r\n", "\n")
	os.Exit(runAndReport(src, ""))
}
