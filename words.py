"""
ZhuYinCode vocabulary: every Zhuyin keyword is defined here.
Keywords use the MEANING of a Chinese word, and the tone mark is part of the word:
    ㄐㄧㄚ  (加) = plus        ㄐㄧㄚˇ (假) = false
"""

TONE_MARKS = 'ˊˇˋ˙ˉ'

# Types used to declare variables:  zhuyin -> (type, Chinese)
TYPE_WORDS = {
    'ㄅㄧㄢˋㄕㄨˋ':   ('var',   '變數'),
    'ㄓㄥˇㄕㄨˋ':     ('int',   '整數'),
    'ㄒㄧㄠˇㄕㄨˋ':   ('float', '小數'),
    'ㄗˋㄔㄨㄢˋ':     ('str',   '字串'),
    'ㄅㄨˋㄌㄧㄣˊ':   ('bool',  '布林'),
    'ㄌㄧㄝˋㄅㄧㄠˇ': ('list',  '列表'),
    'ㄗˋㄉㄧㄢˇ':     ('dict',  '字典'),
    'ㄐㄧˊㄏㄜˊ':     ('set',   '集合'),
}

# Keywords:  zhuyin -> (token type, Chinese)
KEYWORDS = {
    'ㄧㄣˋㄔㄨ':     ('PRINT',    '印出'),
    'ㄖㄨˊㄍㄨㄛˇ':  ('IF',       '如果'),
    'ㄐㄧㄡˋ':       ('THEN',     '就'),
    'ㄈㄡˇㄗㄜˊ':    ('ELSE',     '否則'),
    'ㄐㄧㄝˊㄕㄨˋ':  ('END',      '結束'),
    'ㄉㄤ':          ('WHILE',    '當'),
    'ㄕˊ':           ('DO',       '時'),
    'ㄘㄨㄥˊ':       ('FOR',      '從'),
    'ㄉㄠˋ':         ('TO',       '到'),
    'ㄓㄣ':          ('TRUE',     '真'),
    'ㄐㄧㄚˇ':       ('FALSE',    '假'),
    'ㄎㄨㄥ':        ('NULL',     '空'),
    'ㄅㄠㄏㄢˊ':     ('CONTAINS', '包含'),
}

# Operators:  zhuyin -> (operator, Chinese)
OP_WORDS = {
    'ㄕㄜˋㄨㄟˊ':          ('=',  '設為'),     # assign
    'ㄐㄧㄚ':              ('+',  '加'),
    'ㄐㄧㄢˇ':             ('-',  '減'),
    'ㄔㄥˊ':               ('*',  '乘'),
    'ㄔㄨˊ':               ('/',  '除'),
    'ㄩˊㄕㄨˋ':            ('%',  '餘數'),
    'ㄉㄥˇㄩˊ':            ('==', '等於'),     # compare
    'ㄅㄨˋㄉㄥˇㄩˊ':       ('!=', '不等於'),
    'ㄉㄚˋㄩˊ':            ('>',  '大於'),
    'ㄒㄧㄠˇㄩˊ':          ('<',  '小於'),
    'ㄉㄚˋㄩˊㄉㄥˇㄩˊ':    ('>=', '大於等於'),
    'ㄒㄧㄠˇㄩˊㄉㄥˇㄩˊ':  ('<=', '小於等於'),
    'ㄈㄨˋ':               ('-',  '負'),       # negative sign
}

# Built-in functions for lists, dictionaries and sets:  zhuyin -> (Chinese, English)
BUILTIN_WORDS = {
    'ㄔㄤˊㄉㄨˋ':      ('長度', 'length'),
    'ㄐㄧㄚㄖㄨˋ':     ('加入', 'append'),
    'ㄕㄢㄔㄨˊ':       ('刪除', 'delete'),
    'ㄐㄧㄢˋ':         ('鍵',   'keys'),
    'ㄓˊ':             ('值',   'values'),
    'ㄆㄞˊㄒㄩˋ':      ('排序', 'sort'),
    'ㄗㄨㄥˇㄏㄜˊ':    ('總和', 'sum'),
    'ㄗㄨㄟˋㄉㄚˋ':    ('最大', 'max'),
    'ㄗㄨㄟˋㄒㄧㄠˇ':  ('最小', 'min'),
}

COMMENT_LINE = 'ㄓㄨˋ'        # 註: comment until end of line (# also works)
COMMENT_OPEN = 'ㄓㄨˋㄎㄞ'    # 註開: block comment start
COMMENT_CLOSE = 'ㄓㄨˋㄍㄨㄢ'  # 註關: block comment end

EN = {
    'var': 'var', 'int': 'int', 'float': 'float', 'str': 'string', 'bool': 'bool',
    'list': 'list', 'dict': 'dict', 'set': 'set', 'PRINT': 'print', 'IF': 'if', 'THEN': 'then',
    'ELSE': 'else', 'END': 'end', 'WHILE': 'while', 'DO': 'do', 'FOR': 'for', 'TO': 'to',
    'TRUE': 'true', 'FALSE': 'false', 'NULL': 'null', 'CONTAINS': 'contains',
    '=': 'assign', '+': 'plus', '-': 'minus', '*': 'times', '/': 'divide', '%': 'mod',
    '==': 'equal', '!=': 'not equal', '>': 'greater than', '<': 'less than',
    '>=': 'greater or equal', '<=': 'less or equal',
}

# zhuyin -> English meaning (used in error messages and the HTML report)
MEANING = {}
for _table in (TYPE_WORDS, KEYWORDS, OP_WORDS):
    for _w, (_t, _zh) in _table.items():
        MEANING[_w] = EN[_t]
MEANING['ㄈㄨˋ'] = 'negative'
for _w, (_zh, _en) in BUILTIN_WORDS.items():
    MEANING[_w] = _en


def strip_tones(word):
    return ''.join(c for c in word if c not in TONE_MARKS)


def word_name(word):
    """ㄧㄣˋㄔㄨ -> 'ㄧㄣˋㄔㄨ (print)'"""
    return f'{word} ({MEANING[word]})' if word in MEANING else f'"{word}"'


def suggest(word):
    """Wrong tone? ㄧㄣˋㄔㄨˋ -> '. Did you mean ㄧㄣˋㄔㄨ (print)? Check the tone!'"""
    base = strip_tones(word)
    for w in MEANING:
        if w != word and strip_tones(w) == base:
            return f'. Did you mean {word_name(w)}? Check the tone!'
    return ''
