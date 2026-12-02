package tests

import (
	"io/fs"
	"os"
	"strings"
	"testing"
)

// `macdoc ask` runs on the Mac and nothing leaves it (ADR 0018): neither the Go
// package (the evals included) nor the Swift helper may use the network.
func TestAskHasNoNetworkCode(t *testing.T) {
	goBad := []string{`"net/http"`, `"net"`, `"net/rpc"`, `"crypto/tls"`, `"golang.org/x/net`}
	root := os.DirFS("..")
	err := fs.WalkDir(root, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		b, err := fs.ReadFile(root, path)
		if err != nil {
			return err
		}
		for _, bad := range goBad {
			if strings.Contains(string(b), bad) {
				t.Errorf("%s imports %s", path, bad)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	b, err := os.ReadFile("../../../helper/ask/main.swift")
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"URLSession", "URLRequest", "import Network", "NWConnection", "CFNetwork", "WebSocket"} {
		if strings.Contains(string(b), bad) {
			t.Errorf("helper/ask/main.swift uses %s", bad)
		}
	}
}
