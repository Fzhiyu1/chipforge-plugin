# ChipForge Plugin Development Guidelines

## Language Policy

This is an open-source project targeting international developers.

**All content must be in English:**
- Code and variable names
- Comments
- Commit messages
- README and documentation

## Project Overview

Claude Code plugin for AI-powered FPGA development.

## Git Rules

- Do NOT push automatically
- Always wait for user confirmation before pushing

## Build Commands

### Knowledge Graph Tool (Go)
```bash
cd tools/kg && go build -o ../../bin/chipforge-kg.exe
```

## Testing

```bash
# Test knowledge graph
./bin/chipforge-kg.exe help

# Test iverilog
./bin/iverilog/iverilog.exe -v
```
