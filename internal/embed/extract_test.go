package embed

import (
	"archive/tar"
	"compress/gzip"
	"os"
	"path/filepath"
	"testing"
)

// The macOS ONNX Runtime archive holds a debug file with the same name as the library.
// Until 0.2.2 it was extracted over the library, and local embeddings never started on a Mac.
func TestExtractTgzLibSkipsDebugSymbols(t *testing.T) {
	dir := t.TempDir()
	tgz := filepath.Join(dir, "ort.tgz")
	f, err := os.Create(tgz)
	if err != nil {
		t.Fatal(err)
	}
	gz := gzip.NewWriter(f)
	tw := tar.NewWriter(gz)
	for _, e := range []struct{ name, body string }{
		{"onnxruntime-osx-arm64-1.22.0/lib/libonnxruntime.1.22.0.dylib", "library"},
		{"onnxruntime-osx-arm64-1.22.0/lib/libonnxruntime.1.22.0.dylib.dSYM/Contents/Resources/DWARF/libonnxruntime.1.22.0.dylib", "debug symbols"},
	} {
		if err := tw.WriteHeader(&tar.Header{Name: e.name, Typeflag: tar.TypeReg, Mode: 0644, Size: int64(len(e.body))}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(e.body)); err != nil {
			t.Fatal(err)
		}
	}
	tw.Close()
	gz.Close()
	f.Close()

	out := filepath.Join(dir, "out")
	if err := os.Mkdir(out, 0700); err != nil {
		t.Fatal(err)
	}
	if err := extractTgzLib(tgz, out); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(out, "libonnxruntime.1.22.0.dylib"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "library" {
		t.Fatalf("library was replaced by %q", got)
	}
}
