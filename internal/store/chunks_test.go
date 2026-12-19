package store

import (
	"path/filepath"
	"testing"
)

func TestGetUnchunkedDocuments(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "m.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	with := &Document{Content: "has a chunk", Workspace: "default"}
	without := &Document{Content: "has no chunk", Workspace: "default"}
	for _, d := range []*Document{with, without} {
		if err := s.Add(d); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.AddChunks(with.ID, []string{with.Content}); err != nil {
		t.Fatal(err)
	}
	docs, err := s.GetUnchunkedDocuments()
	if err != nil {
		t.Fatal(err)
	}
	if len(docs) != 1 || docs[0].ID != without.ID || docs[0].Content != without.Content {
		t.Fatalf("want only the document without chunks, got %+v", docs)
	}
}
