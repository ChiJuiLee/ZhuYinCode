"""
Live demo: paste your own ZhuYinCode and run it.

    python paste_demo.py      (or double-click paste_demo.bat on Windows)

1. Paste the code under 【Input Code】
2. Type RUN on a new line and press Enter -> 【Output】
3. Paste the next program, or type EXIT to quit
"""
import os
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))

from zhuyincode import paste_mode   # noqa: E402

if __name__ == '__main__':
    for stream in (sys.stdout, sys.stderr):
        try:
            stream.reconfigure(encoding='utf-8', errors='replace')
        except AttributeError:
            pass
    sys.exit(paste_mode())
