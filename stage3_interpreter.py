"""
Stage 3: Execution — walks the syntax tree and runs it.
"""
from errors import RuntimeErr
from words import suggest, word_name, BUILTIN_WORDS

DEFAULTS = {'int': 0, 'float': 0.0, 'str': '', 'bool': False, 'var': None}


def to_str(v, nested=False):
    """How values are printed."""
    if v is None:
        return 'null'
    if v is True:
        return 'true'
    if v is False:
        return 'false'
    if isinstance(v, float):
        return repr(round(v, 10))
    if isinstance(v, str):
        return f'"{v}"' if nested else v
    if isinstance(v, list):
        return '[' + ', '.join(to_str(x, True) for x in v) + ']'
    if isinstance(v, dict):
        return '{' + ', '.join(f'{to_str(k, True)}: {to_str(x, True)}' for k, x in v.items()) + '}'
    if isinstance(v, set):
        if not v:
            return 'set()'                       # {} would look like an empty dict
        try:
            items = sorted(v)                    # print a set in order
        except TypeError:
            items = sorted(v, key=str)
        return '{' + ', '.join(to_str(x, True) for x in items) + '}'
    return str(v)


def is_num(v):
    return isinstance(v, (int, float)) and not isinstance(v, bool)


class Interpreter:
    def __init__(self, out=print):
        self.out = out
        self.vars = {}

    def run(self, program):
        self.run_block(program)

    def run_block(self, stmts):
        for s in stmts:
            self.run_stmt(s)

    # ── statements ──
    def run_stmt(self, s):
        kind, line = s[0], s[1]
        if kind == 'declare':
            _, _, vtype, name, value = s
            if value is not None:
                v = self.eval(value)
                if vtype == 'set' and isinstance(v, list):   # a list becomes a set: duplicates removed
                    v = self.make_set(v, line)
                self.vars[name] = v
            elif vtype == 'list':
                self.vars[name] = []
            elif vtype == 'dict':
                self.vars[name] = {}
            elif vtype == 'set':
                self.vars[name] = set()
            else:
                self.vars[name] = DEFAULTS[vtype]
        elif kind == 'assign':
            _, _, target, value = s
            v = self.eval(value)
            if target[0] == 'name':
                self.lookup(target[2], line)                 # must be declared first
                self.vars[target[2]] = v
            else:
                box, key = self.eval(target[2]), self.eval(target[3])
                if isinstance(box, list):
                    self.check_index(box, key, line)
                elif not isinstance(box, dict):
                    raise RuntimeErr('only a list or dict can be changed with [ ]', line)
                box[key] = v
        elif kind == 'print':
            self.out(' '.join(to_str(self.eval(a)) for a in s[2]))
        elif kind == 'if':
            _, _, cond, then_body, else_body = s
            self.run_block(then_body if self.eval(cond) else else_body)
        elif kind == 'while':
            _, _, cond, body = s
            while self.eval(cond):
                self.run_block(body)
        elif kind == 'for':
            _, _, var, start, end, body = s
            i, stop = self.eval(start), self.eval(end)
            while i <= stop:
                self.vars[var] = i
                self.run_block(body)
                i += 1
        elif kind == 'expr':
            self.eval(s[2])

    # ── expressions ──
    def eval(self, e):
        kind, line = e[0], e[1]
        if kind == 'value':
            return e[2]
        if kind == 'name':
            return self.lookup(e[2], line)
        if kind == 'list':
            return [self.eval(x) for x in e[2]]
        if kind == 'dict':
            return {self.eval(k): self.eval(v) for k, v in e[2]}
        if kind == 'set':
            return self.make_set([self.eval(x) for x in e[2]], line)
        if kind == 'neg':
            v = self.eval(e[2])
            if not is_num(v):
                raise RuntimeErr('ㄈㄨˋ (negative) only works on numbers', line)
            return -v
        if kind == 'index':
            return self.get_index(self.eval(e[2]), self.eval(e[3]), line)
        if kind == 'call':
            return self.call(e[2], [self.eval(a) for a in e[3]], line)
        if kind == 'binop':
            return self.binop(e[2], self.eval(e[3]), self.eval(e[4]), line)

    def make_set(self, items, line):
        try:
            return set(items)
        except TypeError:
            raise RuntimeErr('a set can only hold numbers, strings and booleans', line)

    def lookup(self, name, line):
        if name not in self.vars:
            hint = suggest(name) or ' (declare it first, e.g. ㄓㄥˇㄕㄨˋ x ㄕㄜˋㄨㄟˊ 0)'
            raise RuntimeErr(f'variable "{name}" is not declared{hint}', line)
        return self.vars[name]

    def binop(self, op, a, b, line):
        if op == '+' and (isinstance(a, str) or isinstance(b, str)):
            return to_str(a) + to_str(b)                     # "text" + anything
        if isinstance(a, set) and isinstance(b, set) and op in ('+', '-', '*'):
            return {'+': a | b, '-': a - b, '*': a & b}[op]  # union / difference / intersection
        if op in ('+', '-', '*', '/', '%'):
            if not (is_num(a) and is_num(b)):
                raise RuntimeErr(f'cannot use {op} on {to_str(a, True)} and {to_str(b, True)}', line)
            if op == '+':
                return a + b
            if op == '-':
                return a - b
            if op == '*':
                return a * b
            if b == 0:
                raise RuntimeErr('division by zero', line)
            if op == '%':
                return a % b
            if isinstance(a, int) and isinstance(b, int) and a % b == 0:
                return a // b                                # 12 / 4 = 3
            return a / b                                     # 12 / 5 = 2.4
        if op == '==':
            return a == b
        if op == '!=':
            return a != b
        if op == 'CONTAINS':
            return b in a
        try:
            return {'<': a < b, '>': a > b, '<=': a <= b, '>=': a >= b}[op]
        except TypeError:
            raise RuntimeErr(f'cannot compare {to_str(a, True)} and {to_str(b, True)}', line)

    def check_index(self, lst, i, line):
        if not isinstance(i, int) or not -len(lst) <= i < len(lst):
            raise RuntimeErr(f'index {to_str(i, True)} out of range (length is {len(lst)})', line)

    def get_index(self, box, key, line):
        if isinstance(box, (list, str)):
            self.check_index(box, key, line)
            return box[key]
        if isinstance(box, dict):
            if key not in box:
                raise RuntimeErr(f'key {to_str(key, True)} not found in dict', line)
            return box[key]
        raise RuntimeErr(f'cannot use [ ] on {to_str(box, True)}', line)

    # ── built-in functions for lists, dicts and sets ──
    def call(self, name, args, line):
        if name not in BUILTIN_WORDS:
            raise RuntimeErr(f'no function named "{name}"{suggest(name)}', line)
        en = BUILTIN_WORDS[name][1]
        need = 2 if en in ('append', 'delete') else 1
        if len(args) != need:
            raise RuntimeErr(f'{word_name(name)} takes {need} argument(s) but got {len(args)}', line)
        x = args[0]
        try:
            if en == 'length':
                return len(x)
            if en == 'append':
                if isinstance(x, set):
                    x.add(args[1])
                else:
                    x.append(args[1])
                return None
            if en == 'delete':
                if isinstance(x, set):
                    if args[1] not in x:
                        raise RuntimeErr(f'{to_str(args[1], True)} is not in the set', line)
                    x.remove(args[1])
                else:
                    del x[args[1]]
                return None
            if en == 'keys':
                return list(x.keys())
            if en == 'values':
                return list(x.values())
            if en == 'sort':
                return sorted(x)
            if en == 'sum':
                return sum(x)
            if en == 'max':
                return max(x)
            if en == 'min':
                return min(x)
        except (TypeError, AttributeError, KeyError, IndexError, ValueError):
            raise RuntimeErr(f'{word_name(name)} cannot be used on {to_str(x, True)}', line)
