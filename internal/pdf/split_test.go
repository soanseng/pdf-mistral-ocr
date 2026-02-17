package pdf

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPageCount(t *testing.T) {
	pdfPath := findTestPDF(t)

	count, err := PageCount(pdfPath)
	if err != nil {
		t.Fatalf("PageCount: %v", err)
	}

	if count != 337 {
		t.Errorf("expected 337 pages, got %d", count)
	}
}

func TestSplit(t *testing.T) {
	pdfPath := findTestPDF(t)

	tmpDir := t.TempDir()
	chunks, err := Split(pdfPath, tmpDir)
	if err != nil {
		t.Fatalf("Split: %v", err)
	}

	if len(chunks) != 4 {
		t.Fatalf("expected 4 chunks, got %d", len(chunks))
	}

	expected := []struct {
		start, end int
	}{
		{1, 100},
		{101, 200},
		{201, 300},
		{301, 337},
	}

	for i, chunk := range chunks {
		if chunk.StartPage != expected[i].start || chunk.EndPage != expected[i].end {
			t.Errorf("chunk %d: expected pages %d-%d, got %d-%d",
				i, expected[i].start, expected[i].end, chunk.StartPage, chunk.EndPage)
		}
		if _, err := os.Stat(chunk.Path); err != nil {
			t.Errorf("chunk %d: file not found: %v", i, err)
		}
	}
}

func findTestPDF(t *testing.T) string {
	t.Helper()
	// Look for the test PDF relative to the project root.
	root := filepath.Join("..", "..")
	matches, _ := filepath.Glob(filepath.Join(root, "龙之火*上*.pdf"))
	if len(matches) == 0 {
		t.Skip("test PDF not found")
	}
	return matches[0]
}
