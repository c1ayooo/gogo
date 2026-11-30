package core

import (
	"bytes"
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"

	"github.com/chainreactors/gogo/v2/pkg"
	"github.com/chainreactors/utils"
	"github.com/chainreactors/utils/parsers"
)

// A --port-config file is a per-call override: the call uses the file's
// presets, and the library-level table is what it was before the call.
func TestPortConfigFileIsPerCall(t *testing.T) {
	if err := pkg.LoadPortConfig(""); err != nil {
		t.Fatalf("LoadPortConfig: %v", err)
	}
	library := utils.PrePort

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("<html><body>per-call-target</body></html>"))
	}))
	t.Cleanup(server.Close)
	_, port, err := net.SplitHostPort(server.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "port.yaml")
	content := "- name: brick-per-call\n  ports:\n    - \"" + port + "\"\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	var mu sync.Mutex
	var targets []string
	err = RunWithArgs(context.Background(), []string{
		"-i", "127.0.0.1", "-p", "brick-per-call", "--port-config", path,
		"-t", "1", "--timeout", "2", "-q",
	}, RunOptions{Output: &buf, OnResult: func(result *parsers.GOGOResult) {
		mu.Lock()
		targets = append(targets, result.GetTarget())
		mu.Unlock()
	}})
	if err != nil {
		t.Fatalf("RunWithArgs: %v\n%s", err, buf.String())
	}
	if !slices.Contains(targets, "127.0.0.1:"+port) {
		t.Fatalf("the call did not use the --port-config file; targets: %v", targets)
	}
	if utils.PrePort != library {
		t.Fatal("the per-call port config stayed in the library table")
	}
	if got := utils.PrePort.ChoicePort("brick-per-call"); len(got) != 1 || got[0] != "brick-per-call" {
		t.Fatalf("the file's preset is still in the library table: %v", got)
	}
}
