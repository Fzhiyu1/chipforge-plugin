---
name: chipforge
description: >
  AI-powered FPGA development toolkit.
  Use when user asks to "check verilog", "run simulation", "analyze waveform",
  "create knowledge graph", "add signal", "query relations" or "design analysis".
allowed-tools: Bash, Read, Write
user-invocable: true
---

# ChipForge AI

AI-powered FPGA development toolkit for Verilog simulation and design analysis.

## Part 1: Verilog Simulation

### Tools Location
- iverilog: `${SKILL_DIR}/bin/iverilog/iverilog.exe`
- vvp: `${SKILL_DIR}/bin/iverilog/vvp.exe`
- vcd2wavedrom: `${SKILL_DIR}/bin/vcd2wavedrom.exe`

### Syntax Check
```bash
${SKILL_DIR}/bin/iverilog/iverilog.exe -t null *.v
```

### Compile and Simulate
```bash
${SKILL_DIR}/bin/iverilog/iverilog.exe -o sim.vvp *.v
${SKILL_DIR}/bin/iverilog/vvp.exe sim.vvp
```

### Waveform Analysis
```bash
${SKILL_DIR}/bin/vcd2wavedrom.exe -i <vcd_file> --top
```

## Part 2: Knowledge Graph

### Tool Location
- chipforge-kg: `${SKILL_DIR}/bin/chipforge-kg.exe`

### Node Types
- Signal: Hardware signal
- StateTransition: FSM state transition
- SignalExample: Signal usage example

### Relation Types
- EXAMPLES: Signal has example
- STATETRANSITION: State transition relation
- RELATED: General relation

### Commands

Initialize graph:
```bash
${SKILL_DIR}/bin/chipforge-kg.exe init <graph-id>
```

Add node:
```bash
${SKILL_DIR}/bin/chipforge-kg.exe add-node <graph-id> <id> <type> [properties-json]
```

Add relation:
```bash
${SKILL_DIR}/bin/chipforge-kg.exe add-relation <graph-id> <from> <to> <type>
```

Query nodes (BFS):
```bash
${SKILL_DIR}/bin/chipforge-kg.exe query <graph-id> <node-id> [depth]
```

List nodes:
```bash
${SKILL_DIR}/bin/chipforge-kg.exe list <graph-id> [type]
```

Update node:
```bash
${SKILL_DIR}/bin/chipforge-kg.exe update-node <graph-id> <id> <properties-json>
```

Delete node:
```bash
${SKILL_DIR}/bin/chipforge-kg.exe delete-node <graph-id> <id>
```

Delete relation:
```bash
${SKILL_DIR}/bin/chipforge-kg.exe delete-relation <graph-id> <from> <to> <type>
```
