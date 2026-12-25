"""
自動測試：執行 examples/ 底下每個 .zyc，跟 expected/ 裡的標準答案比對。

    python run_tests.py            比對
    python run_tests.py --update   重新產生標準答案
"""
import glob
import os
import subprocess
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
for stream in (sys.stdout, sys.stderr):
    try:
        stream.reconfigure(encoding='utf-8', errors='replace')
    except AttributeError:
        pass


def run(path):
    env = dict(os.environ, PYTHONIOENCODING='utf-8')
    r = subprocess.run([sys.executable, '-u', os.path.join(HERE, 'zhuyincode.py'), path],
                       stdout=subprocess.PIPE, stderr=subprocess.STDOUT, env=env)
    return r.stdout.decode('utf-8').replace('\r\n', '\n')


def main():
    update = '--update' in sys.argv
    files = sorted(glob.glob(os.path.join(HERE, 'examples', '*.zyc'))) + \
        sorted(glob.glob(os.path.join(HERE, 'examples', 'errors', '*.zyc')))
    os.makedirs(os.path.join(HERE, 'expected'), exist_ok=True)
    passed = 0
    for f in files:
        name = os.path.splitext(os.path.basename(f))[0]
        exp_path = os.path.join(HERE, 'expected', name + '.out')
        got = run(f)
        if update:
            with open(exp_path, 'w', encoding='utf-8', newline='\n') as fh:
                fh.write(got)
            print(f'  updated  {name}')
            continue
        with open(exp_path, encoding='utf-8') as fh:
            want = fh.read()
        ok = got == want
        passed += ok
        print(f'  {"✔ PASS" if ok else "✘ FAIL"}  {name}')
        if not ok:
            print('---- expected ----\n' + want + '---- got ----\n' + got)
    if not update:
        print(f'\nResult: {passed} / {len(files)} tests passed')
        return 0 if passed == len(files) else 1
    return 0


if __name__ == '__main__':
    sys.exit(main())
