"""Error types: one per compiler stage, all with a line number."""


class ZyError(Exception):
    kind = 'Error'

    def __init__(self, msg, line=None):
        super().__init__(msg)
        self.msg = msg
        self.line = line


class LexError(ZyError):
    kind = 'Lexical Error'     # stage 1


class ParseError(ZyError):
    kind = 'Syntax Error'      # stage 2


class RuntimeErr(ZyError):
    kind = 'Runtime Error'     # stage 3


def format_error(err, source_lines):
    loc = f' (line {err.line})' if err.line else ''
    text = f'✘ {err.kind}{loc}: {err.msg}'
    if err.line and 1 <= err.line <= len(source_lines):
        text += f'\n    {err.line} | {source_lines[err.line - 1].strip()}'
    return text
