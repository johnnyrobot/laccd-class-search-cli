package mcp

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/server"
)

var updateContract = flag.Bool("update-contract", false, "rewrite testdata/contract/tools.golden")

// TestToolContract pins every MCP tool name, its argument names and which are required.
func TestToolContract(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	s := server.NewMCPServer("contract", "0", server.WithToolCapabilities(false))
	RegisterTools(s)
	var lines []string
	for name, st := range s.ListTools() {
		props := make([]string, 0, len(st.Tool.InputSchema.Properties))
		for p := range st.Tool.InputSchema.Properties {
			props = append(props, p)
		}
		sort.Strings(props)
		req := append([]string(nil), st.Tool.InputSchema.Required...)
		sort.Strings(req)
		lines = append(lines, fmt.Sprintf("tool %s | args=%s | required=%s", name, strings.Join(props, ","), strings.Join(req, ",")))
	}
	sort.Strings(lines)
	got := strings.Join(lines, "\n") + "\n"
	path := filepath.Join("testdata", "contract", "tools.golden")
	if *updateContract {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}
	if got != string(want) {
		t.Fatalf("MCP tool contract changed.\n--- want\n%s\n--- got\n%s", want, got)
	}
}
