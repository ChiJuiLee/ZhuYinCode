"""
上台展示用：逐題顯示「Input Code」和「Output」。

    python demo.py              一題一題播放（按 Enter 換下一題）
    python demo.py 3            只跑 Example 3
    python demo.py --no-pause   全部連續印出
    python demo.py --html       產生 demo_report.html（左右對照，可截圖放簡報）
"""
import glob
import html
import os
import re
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)

from errors import ZyError, format_error                      # noqa: E402
from zhuyincode import run_source                            # noqa: E402
from words import MEANING, COMMENT_LINE, COMMENT_OPEN, COMMENT_CLOSE  # noqa: E402

for _s in (sys.stdout, sys.stderr):
    try:
        _s.reconfigure(encoding='utf-8', errors='replace')
    except AttributeError:
        pass


def run_code(src):
    """Compile and run; return the output lines (an error is also a line)."""
    out = []
    try:
        run_source(src, out=lambda text: out.extend(str(text).split('\n')))
    except ZyError as e:
        out.extend(format_error(e, src.splitlines()).split('\n'))
    return out


def load_examples():
    items = []
    for path in sorted(glob.glob(os.path.join(HERE, 'demo', '*.zyc'))):
        with open(path, encoding='utf-8-sig') as f:
            src = f.read()
        first = src.splitlines()[0] if src else ''
        title = first[len(COMMENT_LINE):].strip() if first.startswith(COMMENT_LINE) else os.path.basename(path)
        items.append((title, src, run_code(src)))
    return items


# ── 終端機展示 ──
def show(title, src, out):
    bar = '═' * 50
    print(f'\n{bar}\n  {title}\n{bar}')
    print('【Input Code】')
    for i, line in enumerate(src.rstrip('\n').splitlines(), 1):
        print(f'  {i:>2} │ {line}')
    print('\n【Output】')
    for line in out:
        print(f'>> {line}')


# ── HTML 對照報告 ──
WORD_RE = re.compile(r'[ㄅ-ㄯㆠ-ㆿˊˇˋ˙ˉ]+')


def highlight(line):
    s = line.lstrip()
    if s.startswith(COMMENT_LINE) or s.startswith('#'):
        return f'<span class="cm">{html.escape(line)}</span>'
    parts, pos = [], 0
    for m in re.finditer(r'「[^」]*」|"[^"]*"|' + WORD_RE.pattern, line):
        parts.append(html.escape(line[pos:m.start()]))
        tok = m.group()
        if tok.startswith(('「', '"')):
            parts.append(f'<span class="st">{html.escape(tok)}</span>')
        elif tok.startswith(COMMENT_LINE):
            parts.append(f'<span class="cm">{html.escape(line[m.start():])}</span>')
            pos = len(line)
            break
        elif tok in MEANING:
            parts.append(f'<span class="kw" title="{MEANING[tok]}">{tok}</span>')
        else:
            parts.append(html.escape(tok))
        pos = m.end()
    parts.append(html.escape(line[pos:]))
    return ''.join(parts)


def code_html(src):
    rows, in_block = [], False
    for i, line in enumerate(src.rstrip('\n').splitlines(), 1):
        s = line.strip()
        if s.startswith(COMMENT_OPEN):
            in_block = True
        body = f'<span class="cm">{html.escape(line)}</span>' if in_block else highlight(line)
        if s.startswith(COMMENT_CLOSE):
            in_block = False
        rows.append(f'<span class="ln">{i}</span>{body}')
    return '\n'.join(rows)


def write_html(items, path):
    cards = []
    for title, src, out in items:
        out_html = '\n'.join(
            f'<span class="{"err" if l.startswith("✘") else ""}">&gt;&gt; {html.escape(l)}</span>' for l in out)
        cards.append(f'''
<section>
  <h2>{html.escape(title)}</h2>
  <div class="pair">
    <div><div class="label">Input Code</div><pre class="code">{code_html(src)}</pre></div>
    <div><div class="label">Output</div><pre class="out">{out_html}</pre></div>
  </div>
</section>''')
    page = f'''<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><title>ZhuYinCode Demo</title>
<style>
body{{font-family:"Microsoft JhengHei","PingFang TC","Noto Sans TC",sans-serif;background:#f4f6f3;margin:0;padding:32px;color:#222}}
h1{{margin:0 0 24px;font-size:32px}}
section{{background:#fff;border-radius:12px;padding:20px 24px;margin:0 auto 28px;max-width:1150px;box-shadow:0 2px 8px #0001}}
h2{{margin:0 0 14px;font-size:22px}}
.pair{{display:grid;grid-template-columns:3fr 2fr;gap:18px}} .pair>div{{display:flex;flex-direction:column}}
.label{{font-weight:bold;color:#4a7c59;margin-bottom:6px}}
pre{{margin:0;padding:14px 16px;border-radius:8px;font-size:17px;line-height:1.6;white-space:pre-wrap;
font-family:"Consolas","Microsoft JhengHei",monospace;background:#1e2229;color:#e6e6e6;box-sizing:border-box;flex:1}}
.ln{{display:inline-block;width:2em;color:#6b7280;user-select:none}}
.kw{{color:#7cc4ff;font-weight:bold}} .st{{color:#a5d68a}} .cm{{color:#7f8790;font-style:italic}}
.out{{background:#11161c;color:#d8f5d0}} .err{{color:#ff8a80}}
</style></head><body>
<h1>ZhuYinCode — Test Input / Output</h1>
{''.join(cards)}
</body></html>'''
    with open(path, 'w', encoding='utf-8') as f:
        f.write(page)


def main():
    args = sys.argv[1:]
    items = load_examples()
    if '--html' in args:
        path = os.path.join(HERE, 'demo_report.html')
        write_html(items, path)
        print(f'Generated {path}')
        return
    picks = [int(a) for a in args if a.isdigit()]
    if picks:
        items = [items[p - 1] for p in picks if 1 <= p <= len(items)]
    pause = '--no-pause' not in args and not picks
    for k, (title, src, out) in enumerate(items):
        show(title, src, out)
        if pause and k < len(items) - 1:
            try:
                input('\n(press Enter for the next example)')
            except EOFError:
                pass


if __name__ == '__main__':
    main()
