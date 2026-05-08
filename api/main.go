package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os/exec"
	"strings"
)

type NodeStatus struct {
	Name   string `json:"name"`
	Status string `json:"status"`
}

func getContainerStatus(name string) string {
	cmd := exec.Command("podman", "ps", "--filter", "name="+name, "--format", "{{.Status}}")
	output, err := cmd.Output()
	if err != nil {
		return "error"
	}
	return strings.TrimSpace(string(output))
}

func statusHandler(w http.ResponseWriter, r *http.Request) {
	nodes := []NodeStatus{
		{Name: "node1", Status: getContainerStatus("node1")},
		{Name: "node2", Status: getContainerStatus("node2")},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(nodes)
}

func main() {
	http.HandleFunc("/status", statusHandler)
	fmt.Println("API server starting on :8080")
	http.ListenAndServe(":8080", nil)
}