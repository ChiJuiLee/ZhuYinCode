@echo off
chcp 65001 >nul
cd /d "%~dp0"
echo ===== my_code.zyc =====
type my_code.zyc
echo.
echo ===== Output =====
set PY=
python --version >nul 2>&1
if not errorlevel 1 set PY=python
if not defined PY (
    py --version >nul 2>&1
    if not errorlevel 1 set PY=py
)
if not defined PY (
    echo Python is not installed on this computer. Open demo_report.html instead.
) else (
    %PY% zhuyincode.py my_code.zyc
)
pause
