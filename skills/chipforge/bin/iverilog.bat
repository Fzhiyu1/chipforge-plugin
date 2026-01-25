@echo off
set SCRIPT_DIR=%~dp0
set IVERILOG_VPI_MODULE_PATH=%SCRIPT_DIR%iverilog\lib\ivl
set PATH=%SCRIPT_DIR%iverilog;%PATH%
iverilog.exe %*
