package mcp

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/dklymentiev/agent-memory/internal/store"
)

// Embeddings are stored on chunks, so a short memory without a chunk is invisible to
// semantic search. Until 0.2.2 only texts over 800 characters got chunks.
func TestShortMemoryHasOneCurrentChunk(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", t.TempDir())
	st, err := store.Open(filepath.Join(t.TempDir(), "m.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	s := NewServer(st, "default", "test")

	check := func(want string) {
		t.Helper()
		chunks, err := st.GetAllChunks(0)
		if err != nil {
			t.Fatal(err)
		}
		if len(chunks) != 1 || chunks[0].ChunkText != want {
			t.Fatalf("want one chunk %q, got %+v", want, chunks)
		}
	}

	res, err := s.toolAdd(json.RawMessage(`{"content": "short note"}`))
	if err != nil {
		t.Fatal(err)
	}
	check("short note")
	id := res.(map[string]string)["id"]
	if _, err := s.toolUpdate(json.RawMessage(fmt.Sprintf(`{"id": %q, "content": "changed note"}`, id))); err != nil {
		t.Fatal(err)
	}
	check("changed note")
}
