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

### Syntax Check
```bash
powershell -Command '& "${SKILL_DIR}/bin/iverilog/iverilog.exe" -B "${SKILL_DIR}/bin/iverilog/lib/ivl" -t null "<file.v>"'
```

### Compile and Simulate
```bash
powershell -Command '& "${SKILL_DIR}/bin/iverilog/iverilog.exe" -B "${SKILL_DIR}/bin/iverilog/lib/ivl" -o sim.vvp "<files.v>"'
powershell -Command '& "${SKILL_DIR}/bin/iverilog/vvp.exe" sim.vvp'
```

### Waveform Analysis
```bash
"${SKILL_DIR}/bin/vcd2wavedrom.exe" -i <vcd_file> --top
```

## Part 2: Knowledge Graph

IMPORTANT: Use exact command names below. Do NOT use shortcuts like "add" - use "add-node".

### Node Types (use exactly as shown)
- Signal
- StateTransition
- SignalExample

### Relation Types (use exactly as shown)
- EXAMPLES
- STATETRANSITION
- RELATED

### Commands Reference

#### Initialize a graph
```bash
"${SKILL_DIR}/bin/chipforge-kg.exe" init my_project
```

#### Add a node (props is a JSON string, use escaped quotes)
```bash
"${SKILL_DIR}/bin/chipforge-kg.exe" add-node <graph-id> <node-id> <type> '<json-props>'
```
Examples:
```bash
"${SKILL_DIR}/bin/chipforge-kg.exe" add-node my_project clk Signal '{"width":1,"desc":"clock"}'
"${SKILL_DIR}/bin/chipforge-kg.exe" add-node my_project rst Signal '{"width":1,"desc":"reset"}'
"${SKILL_DIR}/bin/chipforge-kg.exe" add-node my_project tx_fsm StateTransition '{"states":["IDLE","SEND"]}'
```

#### Add a relation
```bash
"${SKILL_DIR}/bin/chipforge-kg.exe" add-relation <graph-id> <from-id> <to-id> <relation-type>
```
Examples:
```bash
"${SKILL_DIR}/bin/chipforge-kg.exe" add-relation my_project clk tx_fsm RELATED
"${SKILL_DIR}/bin/chipforge-kg.exe" add-relation my_project tx_fsm tx_example EXAMPLES
```

#### Query related nodes (BFS traversal)
```bash
"${SKILL_DIR}/bin/chipforge-kg.exe" query <graph-id> <node-id> [depth]
```
Example:
```bash
"${SKILL_DIR}/bin/chipforge-kg.exe" query my_project clk 2
```

#### List all nodes (optionally filter by type)
```bash
"${SKILL_DIR}/bin/chipforge-kg.exe" list <graph-id> [type]
```
Examples:
```bash
"${SKILL_DIR}/bin/chipforge-kg.exe" list my_project
"${SKILL_DIR}/bin/chipforge-kg.exe" list my_project Signal
```

#### Delete node/relation
```bash
"${SKILL_DIR}/bin/chipforge-kg.exe" delete-node <graph-id> <node-id>
"${SKILL_DIR}/bin/chipforge-kg.exe" delete-relation <graph-id> <from> <to> <type>
```

#### Update node properties
```bash
"${SKILL_DIR}/bin/chipforge-kg.exe" update-node <graph-id> <node-id> '<json-props>'
```
