# ChipForge Plugin

AI-powered FPGA development toolkit for Claude Code.

## Features

- **Verilog Simulation**: Syntax check, compile, and simulate using Icarus Verilog
- **Waveform Analysis**: Convert VCD to WaveJSON for visualization
- **Knowledge Graph**: Track signal relationships and design patterns

## Installation

### For Users

Copy the plugin to your Claude plugins directory:

```bash
# Windows
xcopy /E /I . %USERPROFILE%\.claude\plugins\chipforge

# Linux/macOS
cp -r . ~/.claude/plugins/chipforge
```

### For Development

Load plugin directly:

```bash
claude --plugin-dir /path/to/chipforge-plugin --debug
```

## Project Structure

```
chipforge-plugin/
├── .claude-plugin/
│   └── plugin.json          # Plugin metadata
├── skills/
│   └── chipforge/
│       └── SKILL.md         # Skill definition
├── bin/
│   ├── iverilog/            # Icarus Verilog simulator
│   ├── vcd2wavedrom.exe     # VCD to WaveJSON converter
│   └── chipforge-kg.exe     # Knowledge graph CLI
└── tools/
    └── kg/                  # Go source for knowledge graph
```

## Building from Source

### Knowledge Graph Tool

```bash
cd tools/kg
go build -o ../../bin/chipforge-kg.exe
```

## License

MIT
