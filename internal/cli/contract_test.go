package cli

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

var updateContract = flag.Bool("update-contract", false, "rewrite testdata/contract/commands.golden")

// TestCommandContract pins every command path, alias and flag (type and default).
func TestCommandContract(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	for _, k := range []string{"XDG_CONFIG_HOME", "XDG_DATA_HOME", "XDG_STATE_HOME", "XDG_CACHE_HOME"} {
		t.Setenv(k, "")
	}
	var lines []string
	var walk func(c *cobra.Command)
	walk = func(c *cobra.Command) {
		lines = append(lines, fmt.Sprintf("cmd %s | aliases=%s | hidden=%v", c.CommandPath(), strings.Join(c.Aliases, ","), c.Hidden))
		var flags []string
		c.LocalFlags().VisitAll(func(f *pflag.Flag) {
			def := strings.ReplaceAll(f.DefValue, home, "$HOME")
			flags = append(flags, fmt.Sprintf("  flag --%s -%s %s default=%q hidden=%v", f.Name, f.Shorthand, f.Value.Type(), def, f.Hidden))
		})
		sort.Strings(flags)
		lines = append(lines, flags...)
		subs := c.Commands()
		sort.Slice(subs, func(i, j int) bool { return subs[i].Name() < subs[j].Name() })
		for _, s := range subs {
			walk(s)
		}
	}
	walk(RootCmd())
	got := strings.Join(lines, "\n") + "\n"
	path := filepath.Join("testdata", "contract", "commands.golden")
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
		t.Fatalf("command contract changed.\n--- want\n%s\n--- got\n%s", want, got)
	}
}
