"""
Stage 2: Syntax analysis — a hand-written recursive descent parser.
Turns the token list into a syntax tree (nested tuples).

Grammar (EBNF):
  program    -> statement*
  statement  -> TYPE IDENT [ ㄕㄜˋㄨㄟˊ expr ]                        declare
              | ㄧㄣˋㄔㄨ expr { ',' expr }                            print
              | ㄖㄨˊㄍㄨㄛˇ expr ㄐㄧㄡˋ block [ ㄈㄡˇㄗㄜˊ block ] ㄐㄧㄝˊㄕㄨˋ   if / then / else
              | ㄉㄤ expr ㄕˊ block ㄐㄧㄝˊㄕㄨˋ                          while
              | ㄘㄨㄥˊ IDENT ㄕㄜˋㄨㄟˊ expr ㄉㄠˋ expr block ㄐㄧㄝˊㄕㄨˋ    for
              | target ㄕㄜˋㄨㄟˊ expr                                 assign
              | expr
  expr       -> add { ( ㄉㄥˇㄩˊ ㄅㄨˋㄉㄥˇㄩˊ ㄉㄚˋㄩˊ ㄒㄧㄠˇㄩˊ ... ㄅㄠㄏㄢˊ ) add }
  add        -> mul { ( ㄐㄧㄚ | ㄐㄧㄢˇ ) mul }
  mul        -> unary { ( ㄔㄥˊ | ㄔㄨˊ | ㄩˊㄕㄨˋ ) unary }
  unary      -> ㄈㄨˋ unary | postfix
  postfix    -> primary { '[' expr ']' | '(' args ')' }
  primary    -> NUMBER | STRING | ㄓㄣ | ㄐㄧㄚˇ | ㄎㄨㄥ | IDENT | '(' expr ')' | '[' list ']' | '{' dict '}' | '{' set '}'
"""
from errors import ParseError
from words import TYPE_WORDS, word_name, suggest, MEANING

COMPARE = ('==', '!=', '<', '>', '<=', '>=', 'CONTAINS')
NAMES = {'END': 'ㄐㄧㄝˊㄕㄨˋ (end)', 'THEN': 'ㄐㄧㄡˋ (then)', 'DO': 'ㄕˊ (do)', 'TO': 'ㄉㄠˋ (to)',
         '=': 'ㄕㄜˋㄨㄟˊ (assign)', 'IDENT': 'a name', ')': '")"', ']': '"]"', '}': '"}"', ':': '":"'}


def describe(tok):
    if tok.type == 'EOF':
        return 'end of file'
    if tok.type == 'NEWLINE':
        return 'end of line'
    return word_name(tok.value) if tok.value in MEANING else f'"{tok.value}"'


class Parser:
    def __init__(self, tokens):
        self.toks, self.pos = tokens, 0

    # ── helpers ──
    def peek(self, k=0):
        return self.toks[min(self.pos + k, len(self.toks) - 1)]

    def check(self, *types):
        return self.peek().type in types

    def advance(self):
        t = self.peek()
        self.pos = min(self.pos + 1, len(self.toks) - 1)
        return t

    def expect(self, type_):
        if self.check(type_):
            return self.advance()
        t = self.peek()
        raise ParseError(f'expected {NAMES.get(type_, type_)} but found {describe(t)}', t.line)

    def skip_newlines(self):
        while self.check('NEWLINE'):
            self.advance()

    # ── program and blocks ──
    def parse(self):
        self.skip_newlines()
        body = []
        while not self.check('EOF'):
            body.append(self.statement())
            self.end_of_statement(body[-1])
        return body

    def end_of_statement(self, stmt):
        if self.check('EOF'):
            return
        if not self.check('NEWLINE'):
            t = self.peek()
            if stmt[0] == 'expr' and stmt[2][0] == 'name':       # e.g. a keyword with a wrong tone
                word = stmt[2][2]
                raise ParseError(f'unknown word "{word}"{suggest(word)}', stmt[1])
            raise ParseError(f'only one statement per line, unexpected {describe(t)}', t.line)
        self.skip_newlines()

    def block(self, opener, enders):
        self.skip_newlines()
        body = []
        while not self.check(*enders):
            if self.check('EOF'):
                raise ParseError(f'{word_name(opener.value)} on line {opener.line} is missing its ㄐㄧㄝˊㄕㄨˋ (end)',
                                 opener.line)
            body.append(self.statement())
            self.end_of_statement(body[-1])
        return body

    # ── statements ──
    def statement(self):
        t = self.peek()
        if t.type == 'TYPE':
            self.advance()
            name = self.expect('IDENT').value
            value = None
            if self.check('='):
                self.advance()
                value = self.expression()
            return ('declare', t.line, TYPE_WORDS[t.value][0], name, value)

        if t.type == 'PRINT':
            self.advance()
            args = [self.expression()]
            while self.check(','):
                self.advance()
                args.append(self.expression())
            return ('print', t.line, args)

        if t.type == 'IF':
            self.advance()
            cond = self.expression()
            self.expect('THEN')
            then_body = self.block(t, ('ELSE', 'END'))
            else_body = []
            if self.check('ELSE'):
                self.advance()
                else_body = self.block(t, ('END',))
            self.expect('END')
            return ('if', t.line, cond, then_body, else_body)

        if t.type == 'WHILE':
            self.advance()
            cond = self.expression()
            self.expect('DO')
            body = self.block(t, ('END',))
            self.expect('END')
            return ('while', t.line, cond, body)

        if t.type == 'FOR':
            self.advance()
            var = self.expect('IDENT').value
            self.expect('=')
            start = self.expression()
            self.expect('TO')
            end = self.expression()
            body = self.block(t, ('END',))
            self.expect('END')
            return ('for', t.line, var, start, end, body)

        if t.type in ('END', 'ELSE', 'THEN', 'DO', 'TO'):
            raise ParseError(f'unexpected {describe(t)}', t.line)

        expr = self.expression()
        if self.check('='):
            self.advance()
            if expr[0] not in ('name', 'index'):
                raise ParseError('only a variable, list[i] or dict[key] can be assigned', t.line)
            return ('assign', t.line, expr, self.expression())
        return ('expr', t.line, expr)

    # ── expressions (low to high precedence) ──
    def expression(self):
        left = self.additive()
        while self.check(*COMPARE):
            op = self.advance()
            left = ('binop', op.line, op.type, left, self.additive())
        return left

    def additive(self):
        left = self.term()
        while self.check('+', '-'):
            op = self.advance()
            left = ('binop', op.line, op.type, left, self.term())
        return left

    def term(self):
        left = self.unary()
        while self.check('*', '/', '%'):
            op = self.advance()
            left = ('binop', op.line, op.type, left, self.unary())
        return left

    def unary(self):
        if self.check('-'):
            op = self.advance()
            return ('neg', op.line, self.unary())
        return self.postfix()

    def postfix(self):
        node = self.primary()
        while True:
            if self.check('['):
                t = self.advance()
                idx = self.expression()
                self.expect(']')
                node = ('index', t.line, node, idx)
            elif self.check('(') and node[0] == 'name':
                t = self.advance()
                node = ('call', t.line, node[2], self.items(')'))
            else:
                return node

    def items(self, closer):
        out = []
        while not self.check(closer):
            out.append(self.expression())
            if not self.check(','):
                break
            self.advance()
        self.expect(closer)
        return out

    def primary(self):
        t = self.advance()
        if t.type in ('NUMBER', 'STRING'):
            return ('value', t.line, t.value)
        if t.type in ('TRUE', 'FALSE', 'NULL'):
            return ('value', t.line, {'TRUE': True, 'FALSE': False, 'NULL': None}[t.type])
        if t.type == 'IDENT':
            return ('name', t.line, t.value)
        if t.type == '(':
            e = self.expression()
            self.expect(')')
            return e
        if t.type == '[':
            return ('list', t.line, self.items(']'))
        if t.type == '{':
            if self.check('}'):                              # {} is an empty dict
                self.advance()
                return ('dict', t.line, [])
            first = self.expression()
            if not self.check(':'):                          # {1, 2, 3} is a set
                items = [first]
                while self.check(','):
                    self.advance()
                    if self.check('}'):
                        break
                    items.append(self.expression())
                self.expect('}')
                return ('set', t.line, items)
            pairs = []                                       # {"key": value} is a dict
            key = first
            while True:
                self.expect(':')
                pairs.append((key, self.expression()))
                if not self.check(','):
                    break
                self.advance()
                if self.check('}'):
                    break
                key = self.expression()
            self.expect('}')
            return ('dict', t.line, pairs)
        raise ParseError(f'expected a value but found {describe(t)}', t.line)
