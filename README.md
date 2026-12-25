# ZhuYinCode

**A programming language written in Zhuyin (ㄅㄆㄇㄈ).**

[中文說明](README_zh.md)

ZhuYinCode is a small programming language whose keywords and operators are written in **Zhuyin (Bopomofo)**, the phonetic alphabet used in Taiwan. Every keyword is the Zhuyin spelling of a Chinese word with the same meaning, and **the tone mark is part of the syntax**.

```
ㄓㄥˇㄕㄨˋ score ㄕㄜˋㄨㄟˊ 85
ㄖㄨˊㄍㄨㄛˇ score ㄉㄚˋㄩˊㄉㄥˇㄩˊ 60 ㄐㄧㄡˋ
    ㄧㄣˋㄔㄨ "pass"
ㄈㄡˇㄗㄜˊ
    ㄧㄣˋㄔㄨ "fail"
ㄐㄧㄝˊㄕㄨˋ
```

Read aloud, this is: *"**int** score **assign** 85. **If** score is **greater than or equal to** 60 **then** **print** pass, **else** **print** fail, **end**."*

The compiler is written from scratch in Python (no PLY, Lex/Yacc or other generators). This project is the final project for **CS321 Introduction to Compiler**.

---

## Features

| Category | Feature |
|---|---|
| Basics | Variables, basic arithmetic, if / else, for and while loops, print, comments |
| Data structures | Array (list), dictionary, set |
| New syntax | **Tone-driven semantics** — the same sound with a different tone is a different word |
| New feature | **Tone-aware error messages** — a wrong tone gets a "Did you mean …?" suggestion |
| New feature | Full-width symbols typed with a Zhuyin keyboard (，：（）) work without switching |
| Errors | Clear messages with line numbers for each compiler stage |

### Same sound, different tone

| Tone A | Meaning | Tone B | Meaning |
|---|---|---|---|
| ㄐㄧㄚ | 加 plus | ㄐㄧㄚˇ | 假 false |
| ㄐㄧㄢˇ | 減 minus | ㄐㄧㄢˋ | 鍵 dictionary keys |
| ㄕㄜˋㄨㄟˊ | 設為 assign | ㄉㄥˇㄩˊ | 等於 equal (compare) |

```
ㄧㄣˋㄔㄨˋ "hi"
```
```
✘ Syntax Error (line 1): unknown word "ㄧㄣˋㄔㄨˋ". Did you mean ㄧㄣˋㄔㄨ (print)? Check the tone!
    1 | ㄧㄣˋㄔㄨˋ "hi"
```

---

## Getting started

### Option 1: Python (3.8 or later, no packages needed)

```
python zhuyincode.py examples/07_showcase.zyc     run a program
python paste_demo.py                              paste mode: paste code, then type RUN
python demo.py                                    step through the demo examples (Enter = next)
python demo.py --html                             build demo_report.html (code and output side by side)
python run_tests.py                               run all tests
```

On Windows you can also double-click `paste_demo.bat`.

### Option 2: Windows without Python

Download [`standalone/ZhuYinCode.exe`](standalone/ZhuYinCode.exe) and double-click it to open paste mode, or run `ZhuYinCode.exe program.zyc`. It is a standalone build of the same language (see [Standalone build](#standalone-build)).

### Option 3: Google Colab

Upload [`colab/ZhuYinCode_demo.ipynb`](colab/ZhuYinCode_demo.ipynb) to Colab, run the first cell, then run each demo cell.

### Paste mode

```
【Input Code】
ㄓㄥˇㄕㄨˋ i ㄕㄜˋㄨㄟˊ 3
ㄉㄤ i ㄉㄚˋㄩˊ 0 ㄕˊ
    ㄧㄣˋㄔㄨ i
    i ㄕㄜˋㄨㄟˊ i ㄐㄧㄢˇ 1
ㄐㄧㄝˊㄕㄨˋ
RUN

【Output】
>> 3
>> 2
>> 1
```

Type `EXIT` to quit. Ready-to-paste examples are in [`demo.txt`](demo.txt).

---

## Language reference

### Data types

| Zhuyin | Chinese | Meaning | Example |
|---|---|---|---|
| ㄅㄧㄢˋㄕㄨˋ | 變數 | var (any type) | `ㄅㄧㄢˋㄕㄨˋ note` |
| ㄓㄥˇㄕㄨˋ | 整數 | int | `ㄓㄥˇㄕㄨˋ x ㄕㄜˋㄨㄟˊ 10` |
| ㄒㄧㄠˇㄕㄨˋ | 小數 | float | `ㄒㄧㄠˇㄕㄨˋ pi ㄕㄜˋㄨㄟˊ 3.14` |
| ㄗˋㄔㄨㄢˋ | 字串 | string | `ㄗˋㄔㄨㄢˋ name ㄕㄜˋㄨㄟˊ "Amy"` |
| ㄅㄨˋㄌㄧㄣˊ | 布林 | bool | `ㄅㄨˋㄌㄧㄣˊ ok ㄕㄜˋㄨㄟˊ ㄓㄣ` |
| ㄌㄧㄝˋㄅㄧㄠˇ | 列表 | array / list | `ㄌㄧㄝˋㄅㄧㄠˇ a ㄕㄜˋㄨㄟˊ [1, 2, 3]` |
| ㄗˋㄉㄧㄢˇ | 字典 | dictionary | `ㄗˋㄉㄧㄢˇ d ㄕㄜˋㄨㄟˊ {"tea": 30}` |
| ㄐㄧˊㄏㄜˊ | 集合 | set | `ㄐㄧˊㄏㄜˊ s ㄕㄜˋㄨㄟˊ {1, 2, 3}` |

### Keywords

| Zhuyin | Chinese | Meaning |
|---|---|---|
| ㄧㄣˋㄔㄨ | 印出 | print |
| ㄖㄨˊㄍㄨㄛˇ / ㄐㄧㄡˋ / ㄈㄡˇㄗㄜˊ | 如果 / 就 / 否則 | if / then / else |
| ㄐㄧㄝˊㄕㄨˋ | 結束 | end (closes every block) |
| ㄉㄤ / ㄕˊ | 當 / 時 | while / do |
| ㄘㄨㄥˊ / ㄉㄠˋ | 從 / 到 | for / to (end value included) |
| ㄓㄣ / ㄐㄧㄚˇ / ㄎㄨㄥ | 真 / 假 / 空 | true / false / null |
| ㄓㄨˋ | 註 | line comment (`#` also works) |
| ㄓㄨˋㄎㄞ … ㄓㄨˋㄍㄨㄢ | 註開 … 註關 | block comment |

### Operators

| Zhuyin | Chinese | Symbol |
|---|---|---|
| ㄕㄜˋㄨㄟˊ | 設為 | `=` assign |
| ㄐㄧㄚ / ㄐㄧㄢˇ / ㄔㄥˊ / ㄔㄨˊ / ㄩˊㄕㄨˋ | 加 / 減 / 乘 / 除 / 餘數 | `+ - * / %` |
| ㄉㄚˋㄩˊ / ㄒㄧㄠˇㄩˊ | 大於 / 小於 | `> <` |
| ㄉㄚˋㄩˊㄉㄥˇㄩˊ / ㄒㄧㄠˇㄩˊㄉㄥˇㄩˊ | 大於等於 / 小於等於 | `>= <=` |
| ㄉㄥˇㄩˊ / ㄅㄨˋㄉㄥˇㄩˊ | 等於 / 不等於 | `== !=` |
| ㄈㄨˋ | 負 | negative sign, e.g. `ㄈㄨˋ 2` |
| ㄅㄠㄏㄢˊ | 包含 | contains (array / dictionary / set) |

For two sets, ㄐㄧㄚ is **union**, ㄔㄥˊ is **intersection** and ㄐㄧㄢˇ is **difference**. A list declared as ㄐㄧˊㄏㄜˊ becomes a set with duplicates removed.

### Built-in functions

| Zhuyin | Chinese | Meaning |
|---|---|---|
| ㄔㄤˊㄉㄨˋ(x) | 長度 | length |
| ㄐㄧㄚㄖㄨˋ(x, item) | 加入 | append / add |
| ㄕㄢㄔㄨˊ(x, key) | 刪除 | delete |
| ㄐㄧㄢˋ(d) / ㄓˊ(d) | 鍵 / 值 | keys / values of a dictionary |
| ㄆㄞˊㄒㄩˋ(x) | 排序 | sorted copy |
| ㄗㄨㄥˇㄏㄜˊ / ㄗㄨㄟˋㄉㄚˋ / ㄗㄨㄟˋㄒㄧㄠˇ | 總和 / 最大 / 最小 | sum / max / min |

### Other rules

- Strings use `"..."` or `「...」`. `"text" ㄐㄧㄚ anything` joins them into a string.
- One statement per line; line breaks are allowed inside `( [ {`.
- Integer division stays an integer when exact (`12 ㄔㄨˊ 4` → `3`), otherwise it is a float (`12 ㄔㄨˊ 5` → `2.4`).
- The symbols `= + - * / % > < >= <= == !=` are also accepted.

---

## Compiler architecture

| Stage | File | What it does |
|---|---|---|
| 1. Lexical analysis | `stage1_lexer.py` | Source → tokens: Zhuyin words with tones, numbers, strings, comments, full-width symbols |
| 2. Syntax analysis | `stage2_parser.py` | Tokens → syntax tree, with a hand-written recursive descent parser (grammar in EBNF at the top of the file) |
| 3. Execution | `stage3_interpreter.py` | Walks the syntax tree and runs it |

All keywords are defined in `words.py`, so the vocabulary can be changed in one place.

### Error messages

| Stage | Errors caught | Example |
|---|---|---|
| Lexical | Unclosed string, unknown character | `✘ Lexical Error (line 2): string is missing its closing "` |
| Syntax | Missing ㄐㄧㄝˊㄕㄨˋ, two statements on one line, wrong tone | `✘ Syntax Error (line 1): unknown word "ㄧㄣˋㄔㄨˋ". Did you mean ㄧㄣˋㄔㄨ (print)? Check the tone!` |
| Runtime | Undeclared variable, division by zero, missing key, index out of range | `✘ Runtime Error (line 5): division by zero` |

Every message shows the line number and the line of code that caused it.

---

## Project structure

```
ZhuYinCode/
├── zhuyincode.py           compiler entry point (file mode and paste mode)
├── words.py                all Zhuyin keywords
├── errors.py               error types and formatting
├── stage1_lexer.py         stage 1: lexer
├── stage2_parser.py        stage 2: parser
├── stage3_interpreter.py   stage 3: interpreter
├── paste_demo.py / .bat    paste your own code and run it
├── demo.py                 step-by-step demo, or HTML report with --html
├── demo.txt                ready-to-paste demo programs
├── run_tests.py            test runner
├── demo/                   12 short examples, one per feature
├── examples/               longer programs, plus error cases in examples/errors/
├── expected/               expected output for every test
├── docs/                   syntax table (xlsx) and test data
├── colab/                  Google Colab notebook
└── standalone/             standalone Windows build (ZhuYinCode.exe and its source)
```

## Testing

```
python run_tests.py
```

runs every program in `examples/` and `examples/errors/` and compares its output with `expected/`. `python run_tests.py --update` regenerates the expected output.

## Standalone build

`standalone/main.go` is a port of the same compiler to Go, so the language can run on Windows computers without Python. It produces the same output as the Python version for every test. To rebuild the exe:

```
cd standalone
GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o ZhuYinCode.exe .
```
