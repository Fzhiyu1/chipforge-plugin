package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
)

// Node types
var validNodeTypes = map[string]bool{
	"Signal":          true,
	"StateTransition": true,
	"SignalExample":   true,
}

// Relation types
var validRelationTypes = map[string]bool{
	"EXAMPLES":        true,
	"STATETRANSITION": true,
	"RELATED":         true,
}

// Node represents a knowledge graph node
type Node struct {
	ID         string                 `json:"id"`
	Type       string                 `json:"type"`
	Properties map[string]interface{} `json:"properties,omitempty"`
}

// Relation represents a knowledge graph relation
type Relation struct {
	From string `json:"from"`
	To   string `json:"to"`
	Type string `json:"type"`
}

// Graph represents the knowledge graph
type Graph struct {
	GraphID   string     `json:"graphId"`
	Nodes     []Node     `json:"nodes"`
	Relations []Relation `json:"relations"`
}

var idPattern = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_-]{0,59}$`)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	cmd := os.Args[1]
	var err error

	switch cmd {
	case "init":
		err = cmdInit()
	case "add-node":
		err = cmdAddNode()
	case "add-relation":
		err = cmdAddRelation()
	case "delete-node":
		err = cmdDeleteNode()
	case "delete-relation":
		err = cmdDeleteRelation()
	case "update-node":
		err = cmdUpdateNode()
	case "query":
		err = cmdQuery()
	case "list":
		err = cmdList()
	case "help", "-h", "--help":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", cmd)
		printUsage()
		os.Exit(1)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`ChipForge Knowledge Graph CLI

Usage:
  chipforge-kg <command> [arguments]

Commands:
  init <graph-id>                              Initialize a new graph
  add-node <graph-id> <id> <type> [props]      Add a node (props: JSON object)
  add-relation <graph-id> <from> <to> <type>   Add a relation
  delete-node <graph-id> <id>                  Delete a node
  delete-relation <graph-id> <from> <to> <type> Delete a relation
  update-node <graph-id> <id> <props>          Update node properties
  query <graph-id> <node-id> [depth]           Query related nodes (BFS)
  list <graph-id> [type]                       List nodes

Node Types: Signal, StateTransition, SignalExample
Relation Types: EXAMPLES, STATETRANSITION, RELATED`)
}

func cmdInit() error {
	if len(os.Args) < 3 {
		return fmt.Errorf("usage: chipforge-kg init <graph-id>")
	}
	graphID := os.Args[2]
	graph := Graph{GraphID: graphID, Nodes: []Node{}, Relations: []Relation{}}
	if err := saveGraph(graphID, &graph); err != nil {
		return err
	}
	fmt.Printf(`{"success":true,"message":"Graph '%s' initialized"}`, graphID)
	return nil
}

func cmdAddNode() error {
	if len(os.Args) < 5 {
		return fmt.Errorf("usage: chipforge-kg add-node <graph-id> <id> <type> [properties-json]")
	}
	graphID, nodeID, nodeType := os.Args[2], os.Args[3], os.Args[4]

	if !idPattern.MatchString(nodeID) {
		return fmt.Errorf("invalid node ID: %s", nodeID)
	}
	if !validNodeTypes[nodeType] {
		return fmt.Errorf("invalid node type: %s", nodeType)
	}

	graph, err := loadOrCreateGraph(graphID)
	if err != nil {
		return err
	}

	for _, n := range graph.Nodes {
		if n.ID == nodeID {
			return fmt.Errorf("node already exists: %s", nodeID)
		}
	}

	node := Node{ID: nodeID, Type: nodeType, Properties: make(map[string]interface{})}
	if len(os.Args) > 5 {
		if err := json.Unmarshal([]byte(os.Args[5]), &node.Properties); err != nil {
			return fmt.Errorf("invalid properties JSON: %v", err)
		}
	}

	graph.Nodes = append(graph.Nodes, node)
	if err := saveGraph(graphID, graph); err != nil {
		return err
	}

	output, _ := json.Marshal(map[string]interface{}{"success": true, "data": node})
	fmt.Println(string(output))
	return nil
}

func cmdAddRelation() error {
	if len(os.Args) < 6 {
		return fmt.Errorf("usage: chipforge-kg add-relation <graph-id> <from> <to> <type>")
	}
	graphID, from, to, relType := os.Args[2], os.Args[3], os.Args[4], os.Args[5]

	if !validRelationTypes[relType] {
		return fmt.Errorf("invalid relation type: %s", relType)
	}

	graph, err := loadOrCreateGraph(graphID)
	if err != nil {
		return err
	}

	if !nodeExists(graph, from) {
		return fmt.Errorf("node not found: %s", from)
	}
	if !nodeExists(graph, to) {
		return fmt.Errorf("node not found: %s", to)
	}

	for _, r := range graph.Relations {
		if r.From == from && r.To == to && r.Type == relType {
			return fmt.Errorf("relation already exists")
		}
	}

	rel := Relation{From: from, To: to, Type: relType}
	graph.Relations = append(graph.Relations, rel)
	if err := saveGraph(graphID, graph); err != nil {
		return err
	}

	output, _ := json.Marshal(map[string]interface{}{"success": true, "data": rel})
	fmt.Println(string(output))
	return nil
}

func cmdDeleteNode() error {
	if len(os.Args) < 4 {
		return fmt.Errorf("usage: chipforge-kg delete-node <graph-id> <id>")
	}
	graphID, nodeID := os.Args[2], os.Args[3]

	graph, err := loadOrCreateGraph(graphID)
	if err != nil {
		return err
	}

	if !nodeExists(graph, nodeID) {
		return fmt.Errorf("node not found: %s", nodeID)
	}

	for _, r := range graph.Relations {
		if r.From == nodeID || r.To == nodeID {
			return fmt.Errorf("cannot delete node with relations")
		}
	}

	newNodes := []Node{}
	for _, n := range graph.Nodes {
		if n.ID != nodeID {
			newNodes = append(newNodes, n)
		}
	}
	graph.Nodes = newNodes

	if err := saveGraph(graphID, graph); err != nil {
		return err
	}

	fmt.Printf(`{"success":true,"message":"Node '%s' deleted"}`, nodeID)
	return nil
}

func cmdDeleteRelation() error {
	if len(os.Args) < 6 {
		return fmt.Errorf("usage: chipforge-kg delete-relation <graph-id> <from> <to> <type>")
	}
	graphID, from, to, relType := os.Args[2], os.Args[3], os.Args[4], os.Args[5]

	graph, err := loadOrCreateGraph(graphID)
	if err != nil {
		return err
	}

	found := false
	newRels := []Relation{}
	for _, r := range graph.Relations {
		if r.From == from && r.To == to && r.Type == relType {
			found = true
		} else {
			newRels = append(newRels, r)
		}
	}

	if !found {
		return fmt.Errorf("relation not found")
	}

	graph.Relations = newRels
	if err := saveGraph(graphID, graph); err != nil {
		return err
	}

	fmt.Printf(`{"success":true,"message":"Relation deleted"}`)
	return nil
}

func cmdUpdateNode() error {
	if len(os.Args) < 5 {
		return fmt.Errorf("usage: chipforge-kg update-node <graph-id> <id> <properties-json>")
	}
	graphID, nodeID, propsJSON := os.Args[2], os.Args[3], os.Args[4]

	graph, err := loadOrCreateGraph(graphID)
	if err != nil {
		return err
	}

	var props map[string]interface{}
	if err := json.Unmarshal([]byte(propsJSON), &props); err != nil {
		return fmt.Errorf("invalid properties JSON: %v", err)
	}

	found := false
	for i, n := range graph.Nodes {
		if n.ID == nodeID {
			graph.Nodes[i].Properties = props
			found = true
			break
		}
	}

	if !found {
		return fmt.Errorf("node not found: %s", nodeID)
	}

	if err := saveGraph(graphID, graph); err != nil {
		return err
	}

	output, _ := json.Marshal(map[string]interface{}{"success": true, "data": graph.Nodes})
	fmt.Println(string(output))
	return nil
}

func cmdQuery() error {
	if len(os.Args) < 4 {
		return fmt.Errorf("usage: chipforge-kg query <graph-id> <node-id> [depth]")
	}
	graphID, nodeID := os.Args[2], os.Args[3]
	depth := 1
	if len(os.Args) > 4 {
		fmt.Sscanf(os.Args[4], "%d", &depth)
	}

	graph, err := loadOrCreateGraph(graphID)
	if err != nil {
		return err
	}

	if !nodeExists(graph, nodeID) {
		return fmt.Errorf("node not found: %s", nodeID)
	}

	nodes := bfsQuery(graph, nodeID, depth)
	relations := getRelationsForNodes(graph, nodes)

	output, _ := json.Marshal(map[string]interface{}{
		"success": true,
		"data": map[string]interface{}{
			"nodes":     nodes,
			"relations": relations,
		},
	})
	fmt.Println(string(output))
	return nil
}

func cmdList() error {
	if len(os.Args) < 3 {
		return fmt.Errorf("usage: chipforge-kg list <graph-id> [type]")
	}
	graphID := os.Args[2]
	filterType := ""
	if len(os.Args) > 3 {
		filterType = os.Args[3]
	}

	graph, err := loadOrCreateGraph(graphID)
	if err != nil {
		return err
	}

	nodes := graph.Nodes
	if filterType != "" {
		filtered := []Node{}
		for _, n := range nodes {
			if n.Type == filterType {
				filtered = append(filtered, n)
			}
		}
		nodes = filtered
	}

	output, _ := json.Marshal(map[string]interface{}{"success": true, "data": nodes})
	fmt.Println(string(output))
	return nil
}

// Helper functions

func getGraphPath(graphID string) string {
	return filepath.Join(".", ".chipforge", graphID+".kg.json")
}

func loadOrCreateGraph(graphID string) (*Graph, error) {
	path := getGraphPath(graphID)
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return &Graph{GraphID: graphID, Nodes: []Node{}, Relations: []Relation{}}, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var graph Graph
	if err := json.Unmarshal(data, &graph); err != nil {
		return nil, err
	}
	return &graph, nil
}

func saveGraph(graphID string, graph *Graph) error {
	path := getGraphPath(graphID)
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(graph, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

func nodeExists(graph *Graph, id string) bool {
	for _, n := range graph.Nodes {
		if n.ID == id {
			return true
		}
	}
	return false
}

func bfsQuery(graph *Graph, startID string, depth int) []Node {
	visited := make(map[string]bool)
	queue := []string{startID}
	depthMap := map[string]int{startID: 0}
	visited[startID] = true

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		currentDepth := depthMap[current]

		if currentDepth >= depth {
			continue
		}

		for _, r := range graph.Relations {
			var neighbor string
			if r.From == current {
				neighbor = r.To
			} else if r.To == current {
				neighbor = r.From
			}

			if neighbor != "" && !visited[neighbor] {
				visited[neighbor] = true
				queue = append(queue, neighbor)
				depthMap[neighbor] = currentDepth + 1
			}
		}
	}

	result := []Node{}
	for _, n := range graph.Nodes {
		if visited[n.ID] {
			result = append(result, n)
		}
	}
	return result
}

func getRelationsForNodes(graph *Graph, nodes []Node) []Relation {
	nodeIDs := make(map[string]bool)
	for _, n := range nodes {
		nodeIDs[n.ID] = true
	}

	result := []Relation{}
	for _, r := range graph.Relations {
		if nodeIDs[r.From] && nodeIDs[r.To] {
			result = append(result, r)
		}
	}
	return result
}
