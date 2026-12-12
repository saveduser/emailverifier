//go:build cgo_smoke

package test_go_pointers

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

// TestCSharedLibrarySmoke builds the c-shared library, compiles a small C
// program against it, and runs the program. It is opt-in because it needs a C
// compiler and does not run on Windows with this POSIX linker setup.
//
//	go test -tags cgo_smoke ./tests
func TestCSharedLibrarySmoke(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX C smoke test is not configured for Windows")
	}

	cc, err := exec.LookPath("cc")
	if err != nil {
		t.Skip("C compiler not available")
	}

	tmp := t.TempDir()
	lib := filepath.Join(tmp, "libverifier.so")

	build := exec.Command("go", "build", "-buildmode=c-shared", "-o", lib, ".")
	build.Dir = ".." // Go module root
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build c-shared failed: %v\n%s", err, out)
	}

	bin := filepath.Join(tmp, "cgo_smoke")
	compile := exec.Command(
		cc,
		filepath.Join("testdata", "cgo_smoke.c"),
		"-I", tmp,
		"-L", tmp,
		"-lverifier",
		"-o", bin,
	)
	if out, err := compile.CombinedOutput(); err != nil {
		t.Fatalf("C compile failed: %v\n%s", err, out)
	}

	run := exec.Command(bin)
	run.Env = append(os.Environ(), "LD_LIBRARY_PATH="+tmp)
	if out, err := run.CombinedOutput(); err != nil {
		t.Fatalf("C smoke test failed: %v\n%s", err, out)
	}
}
