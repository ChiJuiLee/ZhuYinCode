"""
ZhuYinCode compiler.

    python zhuyincode.py program.zyc     run a file
    python zhuyincode.py                 paste mode: paste code, type RUN
"""
import os
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))

from errors import ZyError, format_error            # noqa: E402
from stage1_lexer import tokenize                   # noqa: E402
from stage2_parser import Parser                    # noqa: E402
from stage3_interpreter import Interpreter          # noqa: E402


def run_source(source, out=print):
    """Stage 1 lexer -> stage 2 parser -> stage 3 interpreter."""
    tokens = tokenize(source)
    program = Parser(tokens).parse()
    Interpreter(out).run(program)


def main():
    for stream in (sys.stdout, sys.stderr):
        try:
            stream.reconfigure(encoding='utf-8', errors='replace')
        except AttributeError:
            pass
    if len(sys.argv) == 1:
        return paste_mode()
    with open(sys.argv[1], encoding='utf-8-sig') as f:
        source = f.read()
    return run_and_report(source, prefix='')


def run_and_report(source, prefix='>> '):
    try:
        run_source(source, out=lambda text: print(f'{prefix}{text}'))
        return 0
    except ZyError as e:
        sys.stdout.flush()
        message = format_error(e, source.splitlines())
        if prefix:
            for line in message.split('\n'):
                print(f'{prefix}{line}')
        else:
            print(message, file=sys.stderr)
        return 1


def paste_mode():
    """No file given: paste ZhuYinCode, then type RUN on its own line."""
    print('ZhuYinCode paste mode')
    print('Paste your code, then type RUN on a new line and press Enter. Type EXIT to quit.\n')
    while True:
        lines = []
        print('【Input Code】')
        while True:
            try:
                line = input()
            except EOFError:
                if lines:
                    print('\n【Output】')
                    run_and_report('\n'.join(lines))
                return 0
            command = line.strip().upper()
            if command == 'EXIT':
                return 0
            if command == 'RUN':
                break
            if lines or line.strip():            # skip blank lines before the code
                lines.append(line)
        print('\n【Output】')
        run_and_report('\n'.join(lines))
        print()


if __name__ == '__main__':
    sys.exit(main())
