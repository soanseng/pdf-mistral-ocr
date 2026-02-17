package pdf

import (
	"fmt"
	"path/filepath"

	pdfcpuapi "github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

const MaxPagesPerChunk = 100

// PageCount returns the number of pages in the PDF at the given path.
func PageCount(path string) (int, error) {
	n, err := pdfcpuapi.PageCountFile(path)
	if err != nil {
		return 0, fmt.Errorf("page count: %w", err)
	}
	return n, nil
}

// Chunk represents a range of pages extracted from a PDF.
type Chunk struct {
	Path      string // path to the chunk PDF file
	StartPage int    // 1-based inclusive
	EndPage   int    // 1-based inclusive
}

// Split splits a PDF into chunks of at most MaxPagesPerChunk pages.
// Chunks are written to tmpDir. Caller is responsible for cleaning up tmpDir.
func Split(pdfPath, tmpDir string) ([]Chunk, error) {
	totalPages, err := PageCount(pdfPath)
	if err != nil {
		return nil, err
	}

	if totalPages <= MaxPagesPerChunk {
		return []Chunk{{Path: pdfPath, StartPage: 1, EndPage: totalPages}}, nil
	}

	var chunks []Chunk
	for start := 1; start <= totalPages; start += MaxPagesPerChunk {
		end := start + MaxPagesPerChunk - 1
		if end > totalPages {
			end = totalPages
		}

		chunkPath := filepath.Join(tmpDir, fmt.Sprintf("chunk_%03d-%03d.pdf", start, end))
		pageRange := []string{fmt.Sprintf("%d-%d", start, end)}

		if err := pdfcpuapi.TrimFile(pdfPath, chunkPath, pageRange, model.NewDefaultConfiguration()); err != nil {
			return nil, fmt.Errorf("split pages %d-%d: %w", start, end, err)
		}

		chunks = append(chunks, Chunk{
			Path:      chunkPath,
			StartPage: start,
			EndPage:   end,
		})
	}

	return chunks, nil
}
