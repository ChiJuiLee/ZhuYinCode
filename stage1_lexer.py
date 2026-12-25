"""
Stage 1: Lexical analysis — turns source code into tokens.

  * a run of Zhuyin symbols (with tone marks) is one word, e.g. ㄧㄣˋㄔㄨ
  * the tone matters: ㄐㄧㄚ (plus) and ㄐㄧㄚˇ (false) are different tokens
  * strings: "..." or 「...」
  * full-width symbols （，：）are converted to half-width, so you can type with a Zhuyin keyboard
  * line breaks inside ( [ { are ignored, so a dict or list can span several lines
"""
from errors import LexError
from words import TYPE_WORDS, KEYWORDS, OP_WORDS, TONE_MARKS, COMMENT_LINE, COMMENT_OPEN, COMMENT_CLOSE

ZHUYIN = set(map(chr, range(0x3105, 0x3130))) | set(TONE_MARKS)
FULLWIDTH = {'（': '(', '）': ')', '［': '[', '］': ']', '｛': '{', '｝': '}', '，': ',',
             '：': ':', '＝': '=', '＋': '+', '－': '-', '＊': '*', '／': '/', '％': '%',
             '＜': '<', '＞': '>', '＃': '#', '　': ' '}
for _k in range(10):
    FULLWIDTH[chr(0xFF10 + _k)] = str(_k)

DIGITS = '0123456789'
TWO_CHAR = ('==', '!=', '<=', '>=')
ONE_CHAR = '+-*/%<>=()[]{},:'


class Token:
    def __init__(self, type, value, line):
        self.type, self.value, self.line = type, value, line

    def __repr__(self):
        return f'line {self.line:>3}  {self.type:<9} {self.value!r}'


def tokenize(src):
    tokens, i, line, depth, n = [], 0, 1, 0, len(src)

    def ch(k):
        return FULLWIDTH.get(src[k], src[k])

    def add(type_, value):
        tokens.append(Token(type_, value, line))

    while i < n:
        c = ch(i)

        if c == '\n':                                   # end of statement
            if depth == 0 and tokens and tokens[-1].type != 'NEWLINE':
                add('NEWLINE', '↵')
            i, line = i + 1, line + 1
        elif c in ' \t\r﻿':
            i += 1
        elif c == '#':                                  # comment
            while i < n and src[i] != '\n':
                i += 1

        elif c in DIGITS:                               # number
            j = i
            while j < n and ch(j) in DIGITS:
                j += 1
            if j + 1 < n and ch(j) == '.' and ch(j + 1) in DIGITS:
                j += 1
                while j < n and ch(j) in DIGITS:
                    j += 1
            text = ''.join(ch(k) for k in range(i, j))
            add('NUMBER', float(text) if '.' in text else int(text))
            i = j

        elif c in '"「':                                # string
            close = '"' if c == '"' else '」'
            j = src.find(close, i + 1)
            nl = src.find('\n', i + 1)
            if j == -1 or (nl != -1 and nl < j):
                raise LexError(f'string is missing its closing {close}', line)
            add('STRING', src[i + 1:j])
            i = j + 1

        elif src[i] in ZHUYIN:                          # zhuyin word
            j = i
            while j < n and src[j] in ZHUYIN:
                j += 1
            word = src[i:j].replace('ˉ', '')
            if word == COMMENT_OPEN:                    # block comment
                end = src.find(COMMENT_CLOSE, j)
                if end == -1:
                    raise LexError(f'block comment {COMMENT_OPEN} is missing {COMMENT_CLOSE}', line)
                line += src.count('\n', i, end)
                i = end + len(COMMENT_CLOSE)
                continue
            if word.startswith(COMMENT_LINE):           # line comment
                while i < n and src[i] != '\n':
                    i += 1
                continue
            if word in TYPE_WORDS:
                add('TYPE', word)
            elif word in KEYWORDS:
                add(KEYWORDS[word][0], word)
            elif word in OP_WORDS:
                add(OP_WORDS[word][0], word)
            else:
                add('IDENT', word)
            i = j

        elif c.isalpha() or c == '_':                   # name
            j = i
            while j < n and src[j] not in ZHUYIN and (src[j].isalnum() or src[j] == '_'):
                j += 1
            add('IDENT', src[i:j])
            i = j

        elif i + 1 < n and c + ch(i + 1) in TWO_CHAR:   # symbols
            add(c + ch(i + 1), c + ch(i + 1))
            i += 2
        elif c in ONE_CHAR:
            if c in '([{':
                depth += 1
            elif c in ')]}':
                depth = max(0, depth - 1)
            add(c, c)
            i += 1
        else:
            raise LexError(f'unknown character "{src[i]}"', line)

    if tokens and tokens[-1].type != 'NEWLINE':
        add('NEWLINE', '↵')
    add('EOF', '')
    return tokens
