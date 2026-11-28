//go:build !wasm

package pdf_test

import (
	"os/exec"
	"path/filepath"
	"testing"

	"webtyp.com/tinygo"
)

// webtyp.com/pdf ships its Web Worker binary in webworker/main.go (//go:build wasm && tinygo):
// every app whose build reaches webtyp.com/pdf gets /pdf.wasm + /pdf.worker.js from sitec without
// writing anything. This test compiles that main with TinyGo here, where it is written, so a
// change that breaks it fails in pdf and never in an app.
func TestWebWorker_CompilesWithTinyGo(t *testing.T) {
	bin, err := tinygo.EnsureInstalled()
	if err != nil {
		t.Fatalf("TinyGo is needed to compile the pdf Web Worker: %v", err)
	}
	out := filepath.Join(t.TempDir(), "pdf.wasm")
	cmd := exec.Command(bin, "build", "-target", "wasm", "-no-debug", "-o", out, "./webworker")
	cmd.Dir = ".."
	cmd.Env = append(tinygo.GetEnv(), "GOOS=js", "GOARCH=wasm")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("tinygo build ./webworker failed: %v\n%s", err, output)
	}
}
